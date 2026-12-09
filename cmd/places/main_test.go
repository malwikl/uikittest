package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func testApp(t *testing.T) (app, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "places.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	return app{store: s}, path
}

func request(t *testing.T, handler http.HandlerFunc, method, target string, form url.Values, pathValues map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var body string
	if form != nil {
		body = form.Encode()
	}
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for key, value := range pathValues {
		r.SetPathValue(key, value)
	}
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

func requireContains(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(body, part) {
			t.Errorf("response missing %q", part)
		}
	}
}

func TestBrowseSearchAndDetail(t *testing.T) {
	a, _ := testApp(t)
	w := request(t, a.main("home"), "GET", "/", nil, nil)
	requireContains(t, w.Body.String(), "No saved places yet.", `href="/explore"`, `aria-current="page"`)

	w = request(t, a.main("explore"), "GET", "/explore?q=caf%C3%A9", nil, nil)
	requireContains(t, w.Body.String(), "Corner Café", `name="q"`, `href="/explore"`)
	if strings.Contains(w.Body.String(), `class="row-body " href="/places/cedar-park`) {
		t.Error("search returned a nonmatching row")
	}
	w = request(t, a.main("explore"), "GET", "/explore?q=missing", nil, nil)
	requireContains(t, w.Body.String(), "No places match your search.", "Clear search")

	w = request(t, a.detail, "GET", "/places/cedar-park?from=home", nil, map[string]string{"id": "cedar-park"})
	requireContains(t, w.Body.String(), "Cedar Park", `href="/"`, "Back", `class="selected"`)
	if strings.Contains(w.Body.String(), `aria-label="Search"`) || strings.Contains(w.Body.String(), "Add Place") {
		t.Error("detail page has main-page actions")
	}
	w = request(t, a.detail, "GET", "/places/missing", nil, map[string]string{"id": "missing"})
	if w.Code != http.StatusNotFound {
		t.Errorf("missing detail status = %d", w.Code)
	}
}

func TestChangesPersistAndUndo(t *testing.T) {
	a, path := testApp(t)
	change := func(operation, id string) *httptest.ResponseRecorder {
		return request(t, a.change, "POST", "/change/"+operation+"?from=explore", url.Values{"value": {id}}, map[string]string{"operation": operation})
	}
	if w := change("save", "cedar-park"); w.Code != http.StatusSeeOther {
		t.Fatalf("save status = %d", w.Code)
	}
	reloaded, err := openStore(path)
	if err != nil || !reloaded.snapshot().Saved["cedar-park"] {
		t.Fatalf("saved place not persisted: %v", err)
	}
	w := request(t, a.main("home"), "GET", "/", nil, nil)
	requireContains(t, w.Body.String(), "Cedar Park", "Remove from Saved")
	change("remove", "cedar-park")
	w = request(t, a.main("explore"), "GET", "/explore?done=remove&place=cedar-park", nil, nil)
	requireContains(t, w.Body.String(), "Removed Cedar Park from Saved.", "Undo")
	change("undo", "cedar-park")
	if !a.store.snapshot().Saved["cedar-park"] {
		t.Error("undo did not restore saved place")
	}
	change("thumbnails", "")
	reloaded, err = openStore(path)
	if err != nil || reloaded.snapshot().Thumbnails {
		t.Fatalf("thumbnail preference not persisted: %v", err)
	}
}

func TestAddValidationAndPersistence(t *testing.T) {
	a, path := testApp(t)
	add := func(values url.Values) *httptest.ResponseRecorder {
		return request(t, a.change, "POST", "/change/add?from=explore", values, map[string]string{"operation": "add"})
	}
	w := add(url.Values{"name": {""}, "category": {"invalid"}})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid add status = %d", w.Code)
	}
	requireContains(t, w.Body.String(), "Enter a name", "Choose a category.", `aria-invalid="true"`)
	w = add(url.Values{"name": {"My Place"}, "category": {"Other"}, "notes": {"Notes"}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("add status = %d", w.Code)
	}
	reloaded, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	s := reloaded.snapshot()
	if len(s.Added) != 1 || s.Added[0].Name != "My Place" || !s.Saved[s.Added[0].ID] {
		t.Fatalf("added place not persisted and saved: %+v", s)
	}
}

func TestOfflineSnapshotsContainOnlyPublicData(t *testing.T) {
	for _, page := range []string{"home", "explore", "settings", "cedar-park", "failed", "unavailable"} {
		w := request(t, publicPage, "GET", "/offline/"+page, nil, map[string]string{"page": page})
		if w.Code != http.StatusOK {
			t.Errorf("%s status = %d", page, w.Code)
		}
		if strings.Contains(w.Body.String(), `method="post"`) {
			t.Errorf("%s exposes offline mutations", page)
		}
	}
	w := request(t, publicPage, "GET", "/offline/explore", nil, map[string]string{"page": "explore"})
	requireContains(t, w.Body.String(), "Cedar Park", "offline")
}

func TestGroupedSettingsAndDefaultsPersist(t *testing.T) {
	a, path := testApp(t)
	w := request(t, a.main("settings"), "GET", "/settings", nil, nil)
	requireContains(t, w.Body.String(), "Appearance", "New places", "About", `id="thumbnails"`, `id="material"`, "/settings/defaults", "/settings/components")
	w = request(t, a.change, "POST", "/change/defaults?from=settings", url.Values{"category": {"invalid"}}, map[string]string{"operation": "defaults"})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid defaults = %d", w.Code)
	}
	requireContains(t, w.Body.String(), "Choose a category.", `href="#defaults-form-category"`)
	for operation, values := range map[string]url.Values{
		"defaults": {"category": {"Other"}},
		"opaque":   {"value": {"on"}},
	} {
		w = request(t, a.change, "POST", "/change/"+operation+"?from=settings", values, map[string]string{"operation": operation})
		if w.Code != http.StatusSeeOther {
			t.Fatalf("%s = %d", operation, w.Code)
		}
	}
	reloaded, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	s := reloaded.snapshot()
	if !s.Opaque || s.DefaultCategory != "Other" {
		t.Fatalf("settings not persisted: %+v", s)
	}
	w = request(t, a.main("explore"), "GET", "/explore?add=1", nil, nil)
	requireContains(t, w.Body.String(), `class="opaque"`, `value="Other" selected`)
	w = request(t, a.defaults, "GET", "/settings/defaults", nil, nil)
	requireContains(t, w.Body.String(), "Back", `href="/settings"`, `name="category" value="Other" checked`)
}

func TestEditValidationPersistenceAndPublicIsolation(t *testing.T) {
	a, path := testApp(t)
	w := request(t, a.edit, "GET", "/places/cedar-park/edit?from=home", nil, map[string]string{"id": "cedar-park"})
	requireContains(t, w.Body.String(), "Edit Place", `name="id" value="cedar-park"`, "/places/cedar-park?from=home")
	edit := func(name string) *httptest.ResponseRecorder {
		return request(t, a.change, "POST", "/change/edit?from=home", url.Values{"id": {"cedar-park"}, "name": {name}, "category": {"Other"}, "notes": {"Private notes"}}, map[string]string{"operation": "edit"})
	}
	w = edit("")
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid edit = %d", w.Code)
	}
	requireContains(t, w.Body.String(), `id="edit-place"`, "Private notes", "Check your entry")
	before := a.store.snapshot()
	w = edit("My park")
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/places/cedar-park?from=home" {
		t.Fatalf("edit result = %d %s", w.Code, w.Header().Get("Location"))
	}
	original, _ := before.find("cedar-park")
	if original.Name != "Cedar Park" {
		t.Fatal("mutated published snapshot")
	}
	reloaded, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	item, _ := reloaded.snapshot().find("cedar-park")
	if item.Name != "My park" || item.Notes != "Private notes" {
		t.Fatalf("edit lost: %+v", item)
	}
	w = request(t, publicPage, "GET", "/offline/cedar-park", nil, map[string]string{"page": "cedar-park"})
	if strings.Contains(w.Body.String(), "Private notes") || strings.Contains(w.Body.String(), "Edit Place") {
		t.Fatal("offline public snapshot exposes private edits or actions")
	}
	w = request(t, a.edit, "GET", "/places/missing/edit", nil, map[string]string{"id": "missing"})
	if w.Code != http.StatusNotFound {
		t.Fatal("missing edit should be 404")
	}
}

func TestFailedWritesKeepUserValuesAndCommittedState(t *testing.T) {
	a, _ := testApp(t)
	// A file cannot be used as a parent directory.
	a.store.path = filepath.Join(a.store.path, "child.json")
	w := request(t, a.change, "POST", "/change/defaults?from=settings", url.Values{"category": {"Other"}}, map[string]string{"operation": "defaults"})
	// Make the intended parent a file first.
	if w.Code != http.StatusSeeOther {
		t.Fatalf("setup write = %d", w.Code)
	}
	a.store.path = filepath.Join(a.store.path, "child.json")
	w = request(t, a.change, "POST", "/change/defaults?from=settings", url.Values{"category": {"Outdoors"}}, map[string]string{"operation": "defaults"})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("failed save = %d", w.Code)
	}
	requireContains(t, w.Body.String(), "could not be saved", `value="Outdoors" checked`)
	if a.store.snapshot().DefaultCategory != "Other" {
		t.Fatal("failed write changed committed preference")
	}
}

func TestComponentGalleryIsExplicitlyUnsaved(t *testing.T) {
	a, _ := testApp(t)
	w := request(t, a.components, "GET", "/settings/components", nil, nil)
	requireContains(t, w.Body.String(), "Nothing here is saved", `data-demo`, `type="email"`, `type="date"`, `type="time"`, `type="range"`, `type="number"`, `readonly`, `disabled`, `type="radio"`, `type="checkbox"`)
}

func TestSearchUsesReturnAndAnInlineClearControl(t *testing.T) {
	a, _ := testApp(t)
	w := request(t, a.main("explore"), "GET", "/explore?q=park", nil, nil)
	body := w.Body.String()
	requireContains(t, body, `class="search-field"`, `enterkeyhint="search"`, `class="search-clear"`, `aria-label="Clear search"`, `#clear`)
	fieldStart := strings.Index(body, `class="search-field"`)
	if fieldStart < 0 {
		t.Fatal("search field wrapper missing")
	}
	inputStart := strings.Index(body[fieldStart:], `<input type="search"`)
	if inputStart < 0 {
		t.Fatal("search input missing")
	}
	if !strings.Contains(body[fieldStart:fieldStart+inputStart], `#search`) {
		t.Error("expanded search does not include its own leading icon")
	}
	if strings.Contains(body, "<button>Search</button>") {
		t.Error("search has a redundant submit button")
	}
}

func TestTranslucencySliderPersistsAllThreePositions(t *testing.T) {
	a, path := testApp(t)
	for _, value := range []string{"0", "2", "1"} {
		w := request(t, a.change, "POST", "/change/material?from=settings", url.Values{"value": {value}}, map[string]string{"operation": "material"})
		if w.Code != http.StatusSeeOther {
			t.Fatalf("save material %s = %d", value, w.Code)
		}
		reloaded, err := openStore(path)
		if err != nil {
			t.Fatal(err)
		}
		if materialValue(reloaded.snapshot()) != value {
			t.Fatalf("material %s not persisted", value)
		}
		w = request(t, a.main("settings"), "GET", "/settings", nil, nil)
		requireContains(t, w.Body.String(), `id="material" type="range" name="value" value="`+value+`"`, "More translucent", "Balanced", "Reduced", `data-layout="narrow"`)
		if strings.Contains(w.Body.String(), `src="/nature.jpg"`) {
			t.Error("settings must use a neutral surface")
		}
		if value == "0" {
			requireContains(t, w.Body.String(), `class="more-translucent"`)
		}
		if value == "2" {
			requireContains(t, w.Body.String(), `class="opaque"`)
		}
	}
	w := request(t, a.change, "POST", "/change/material?from=settings", url.Values{"value": {"invalid"}}, map[string]string{"operation": "material"})
	if w.Code != http.StatusUnprocessableEntity || materialValue(a.store.snapshot()) != "1" {
		t.Fatal("invalid material preference changed committed state")
	}
}

func TestSettingsLayoutAndChoicePresentation(t *testing.T) {
	a, _ := testApp(t)
	for _, path := range []string{"/settings", "/settings/defaults", "/settings/components"} {
		handler := a.main("settings")
		if path == "/settings/defaults" {
			handler = a.defaults
		} else if path == "/settings/components" {
			handler = a.components
		}
		w := request(t, handler, "GET", path, nil, nil)
		body := w.Body.String()
		requireContains(t, body, `data-layout="narrow"`)
		if strings.Contains(body, `class="app-background"`) {
			t.Errorf("%s unexpectedly includes a photograph", path)
		}
		if path != "/settings" {
			requireContains(t, body, `data-title="compact"`)
		}
		if path == "/settings/defaults" {
			requireContains(t, body, `field-radio field-checkmarks`)
			requireContains(t, body, `action="/change/defaults?from=settings"`, `>Save</button>`, `data-cancel href="/settings"`)
		}
		if path == "/settings/components" && strings.Contains(body, "Checkmark choice") {
			t.Error("components still includes the removed checkmark choice example")
		}
	}
	browse := request(t, a.main("explore"), "GET", "/explore", nil, nil)
	requireContains(t, browse.Body.String(), `src="/nature.jpg"`)
}

func TestTabLabelPreferencePersists(t *testing.T) {
	a, path := testApp(t)
	for _, value := range []string{"", "on"} {
		w := request(t, a.change, "POST", "/change/tab-labels?from=settings", url.Values{"value": {value}}, map[string]string{"operation": "tab-labels"})
		if w.Code != http.StatusSeeOther {
			t.Fatalf("tab labels save = %d", w.Code)
		}
		reloaded, err := openStore(path)
		if err != nil {
			t.Fatal(err)
		}
		hidden := value != "on"
		if reloaded.snapshot().HideTabLabels != hidden {
			t.Fatal("tab labels not persisted")
		}
		w = request(t, a.main("settings"), "GET", "/settings", nil, nil)
		if strings.Contains(w.Body.String(), "data-tab-labels-hidden") != hidden {
			t.Fatal("incorrect tab label visibility")
		}
		requireContains(t, w.Body.String(), "Show tab labels", `<span class="ui-tab-label">Home</span>`, `<span class="ui-tab-label">Explore</span>`, `<span class="ui-tab-label">Settings</span>`)
	}
}

func TestDensityAndAccentPreferences(t *testing.T) {
	a, path := testApp(t)
	for _, pref := range []struct{ operation, value string }{
		{"compact", "on"}, {"accent", "purple"}, {"thumbnails", "on"},
	} {
		w := request(t, a.change, "POST", "/change/"+pref.operation+"?from=settings",
			url.Values{"value": {pref.value}}, map[string]string{"operation": pref.operation})
		if w.Code != http.StatusSeeOther {
			t.Fatalf("%s save = %d", pref.operation, w.Code)
		}
	}
	reloaded, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if s := reloaded.snapshot(); !s.Compact || s.Accent != "purple" {
		t.Fatalf("appearance not persisted: %+v", s)
	}
	for _, section := range []string{"settings", "explore", "home"} {
		w := request(t, a.main(section), "GET", "/"+section, nil, nil)
		requireContains(t, w.Body.String(), `data-density="compact"`, `data-accent="purple"`)
		if section == "settings" {
			requireContains(t, w.Body.String(), `id="compact"`, `id="accent"`, `value="purple" selected`)
		}
	}
	for _, operation := range []string{"accent", "compact"} {
		w := request(t, a.change, "POST", "/change/"+operation, url.Values{"value": {"invalid"}},
			map[string]string{"operation": operation})
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("invalid %s = %d", operation, w.Code)
		}
	}
	if s := a.store.snapshot(); !s.Compact || s.Accent != "purple" {
		t.Fatal("invalid input changed preferences")
	}
	w := request(t, a.change, "POST", "/change/compact", url.Values{},
		map[string]string{"operation": "compact"})
	if w.Code != http.StatusSeeOther || a.store.snapshot().Compact {
		t.Fatal("compact spacing could not be disabled")
	}
}

func TestSecondaryViewHasCompactParentNavigation(t *testing.T) {
	a, _ := testApp(t)
	w := request(t, a.detail, "GET", "/places/cedar-park?q=park", nil, map[string]string{"id": "cedar-park"})
	body := w.Body.String()
	start := strings.Index(body, `<nav class="tabs tabs-compact"`)
	if start < 0 {
		t.Fatal("missing compact parent navigation")
	}
	end := strings.Index(body[start:], "</nav>")
	if end < 0 {
		t.Fatal("unterminated compact navigation")
	}
	nav := body[start : start+end]
	requireContains(t, nav, `aria-label="Back to section"`, `href="/explore?q=park"`, `<span class="ui-tab-label">Explore</span>`)
	if strings.Count(nav, "<li>") != 1 {
		t.Fatal("secondary navigation must contain only its parent section")
	}
	w = request(t, a.main("explore"), "GET", "/explore", nil, nil)
	body = w.Body.String()
	if strings.Contains(body, `class="tabs tabs-compact"`) {
		t.Fatal("main view incorrectly uses compact navigation")
	}
	requireContains(t, body, `aria-label="Main navigation"`, `<span class="ui-tab-label">Home</span>`, `<span class="ui-tab-label">Explore</span>`, `<span class="ui-tab-label">Settings</span>`)
}
