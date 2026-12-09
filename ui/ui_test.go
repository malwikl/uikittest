package ui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFieldsHaveScopedLabelsDescriptionsAndErrors(t *testing.T) {
	p := Page{Title: "Example", Forms: []Form{
		{ID: "one", Title: "One", Submit: "Save", Fields: []Field{
			{Name: "name", Label: "Name", Placeholder: `Your "name"`, Value: `<script>alert("x")</script>`, Required: true, Hint: "Your name", Error: "Enter a name", MaxLength: 80},
			{Name: "category", Label: "Category", Kind: "select", Value: "stored", Options: []Option{{Value: "stored", Label: "Display label"}}},
		}},
		{ID: "two", Title: "Two", Submit: "Save", Groups: []FieldGroup{{Title: "Choices", Fields: []Field{
			{Name: "name", Label: "Name", Kind: "textarea", Placeholder: "Add a note…"},
			{Name: "choice", Label: "Choice", Kind: "radio", Value: "b", Error: "Choose one", Options: []Option{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}},
		}}}},
	}}
	w := httptest.NewRecorder()
	if err := Render(w, p); err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, part := range []string{
		`for="one-name"`, `id="two-name"`, `maxlength="80"`,
		`aria-describedby="one-name-hint one-name-error"`, `aria-invalid="true"`,
		`href="#two-choice"`, `id="two-choice"`, `<legend>Choices</legend>`,
		`value="stored" selected`, `Display label`, `type="radio" name="choice" value="b" checked`,
		`&lt;script&gt;`,
		`placeholder="Your &#34;name&#34;"`, `placeholder="Add a note…"`,
		`class="field field- field-entry"`,
	} {
		if !strings.Contains(body, part) {
			t.Errorf("missing %q", part)
		}
	}
	if strings.Contains(body, `<script>alert`) {
		t.Error("unescaped user input")
	}
}

func TestGalleryDoesNotSubmitWithoutEnhancement(t *testing.T) {
	w := httptest.NewRecorder()
	if err := Render(w, Page{Forms: []Form{{ID: "example", Title: "Example", Submit: "Try", SubmitDisabled: true}}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), `type="submit" disabled`) {
		t.Error("gallery allows an unenhanced POST")
	}
}

func TestFormControlsKeepGroupingAndNativePickers(t *testing.T) {
	w := httptest.NewRecorder()
	err := Render(w, Page{Forms: []Form{{
		ID: "visit", Title: "Visit", Fields: []Field{
			{Name: "date", Label: "Date", Kind: "date", Min: "2026-01-01"},
			{Name: "time", Label: "Time", Kind: "time", Step: "900"},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{
		`id="visit-date" name="date" type="date"`,
		`min="2026-01-01"`,
		`id="visit-time" name="time" type="time"`,
		`step="900"`,
	} {
		if !strings.Contains(w.Body.String(), part) {
			t.Errorf("missing native picker attribute %q", part)
		}
	}
	css, err := files.ReadFile("assets/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(css), ".choice + .choice") {
		t.Error("choices within one field must not have separators")
	}
	if !strings.Contains(string(css), ".field fieldset > .choice { margin-inline-start: 1.25rem; }") {
		t.Error("choices must be indented beneath their legend")
	}
	icons, err := files.ReadFile("assets/icons.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(icons), `<symbol id="select" viewBox="0 0 16 20"><path d="m3 8 5 5 5-5"/></symbol>`) {
		t.Error("dropdown must use a single downward chevron")
	}
}

func TestGroupedFormsKeepNativeSelectionControls(t *testing.T) {
	w := httptest.NewRecorder()
	err := Render(w, Page{Forms: []Form{{
		ID: "native", Title: "Native controls", Groups: []FieldGroup{{
			Title: "Selection", Help: "Group help", Fields: []Field{
				{Name: "menu", Label: "Dropdown", Kind: "select", Value: "a", Options: []Option{{Value: "a", Label: "A"}}},
				{Name: "single", Label: "Single", Kind: "radio", Value: "a", Options: []Option{{Value: "a", Label: "A"}}},
				{Name: "many", Label: "Multiple", Kind: "checkboxes", Options: []Option{{Value: "a", Label: "A", Selected: true}, {Value: "b", Label: "B", Selected: true}}},
			},
		}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, part := range []string{
		`class="grouped-form"`, `<legend>Selection</legend><div class="form-cells">`,
		`<select id="native-menu" name="menu"`, `type="radio" name="single" value="a" checked`,
		`class="select-control"`, `href="/ui/icons.svg#select"`,
		`type="checkbox" name="many" value="a" checked`, `type="checkbox" name="many" value="b" checked`,
		`</div><p class="hint group-help">Group help</p>`,
	} {
		if !strings.Contains(body, part) {
			t.Errorf("missing %q", part)
		}
	}
	for _, customRole := range []string{`role="listbox"`, `role="combobox"`, `role="option"`} {
		if strings.Contains(body, customRole) {
			t.Errorf("native selection replaced with %s", customRole)
		}
	}
}

func TestFormInsetsFocusAndAccentStayConsistent(t *testing.T) {
	css, err := files.ReadFile("assets/app.css")
	if err != nil {
		t.Fatal(err)
	}
	text := string(css)
	for _, part := range []string{
		`inset-inline: var(--row-inset);`,
		`outline-width: 2px; outline-offset: -2px;`,
		`input[role=switch]:checked::after { background: var(--switch-on); }`,
		`--focus: var(--accent);`,
		`padding-inline-end: 1.75rem;`,
		`inline-size: 1rem; block-size: 1.25rem;`,
		`@media (forced-colors: active)`,
	} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q", part)
		}
	}
	if !strings.Contains(text, "--switch-on:") {
		t.Error("toggle needs a semantic enabled-state color")
	}
}

func TestReusableCompactPageAndCheckmarkChoices(t *testing.T) {
	w := httptest.NewRecorder()
	err := Render(w, Page{Title: "Choose an option", Back: "/parent", Narrow: true, CompactTitle: true,
		Forms: []Form{{ID: "choices", Title: "Options", Submit: "Save", CancelURL: "/parent",
			Groups: []FieldGroup{{Title: "Category", Fields: []Field{{
				Name: "category", Label: "Category", Kind: "radio", ChoiceStyle: "checkmark", Value: "b", Required: true,
				Options: []Option{{Value: "a", Label: "First"}, {Value: "b", Label: "Second"}, {Value: "c", Label: "Unavailable", Disabled: true}},
			}}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, part := range []string{
		`data-layout="narrow"`, `data-title="compact"`, `<div class="page-title sr-only"><h1>Choose an option</h1>`,
		`field-radio field-checkmarks`, `type="radio" name="category" value="b" checked`,
		`type="radio" name="category" value="c"  disabled`, `class="choice-check" aria-hidden="true"`,
		`href="/ui/icons.svg#check"`, `data-cancel href="/parent"`, `>Save</button>`,
	} {
		if !strings.Contains(body, part) {
			t.Errorf("missing %q", part)
		}
	}
	if strings.Count(body, "<h1") != 1 {
		t.Error("compact page must retain exactly one semantic heading")
	}
}

func TestSettingsIconSlotsAndProgressiveHelp(t *testing.T) {
	w := httptest.NewRecorder()
	err := Render(w, Page{Settings: []SettingsGroup{{
		FallbackFooter: "Choose Apply.", Rows: []SettingsRow{
			{Icon: "settings", Toggle: &Toggle{ID: "example", Label: "Example", URL: "/change"}},
			{Icon: "pin", Label: "Category", URL: "/category", Value: "Other"},
			{Icon: "home", Label: "Information", Value: "Local"},
			{Slider: &Slider{ID: "material", Label: "Material", URL: "/change", Hint: "Navigation appearance."}},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, part := range []string{
		`class="has-icon"`, `class="settings-icon"`, `aria-describedby="material-hint"`,
		`id="material-hint">Navigation appearance.</p>`, `<noscript><p class="settings-footer">Choose Apply.</p></noscript>`,
	} {
		if !strings.Contains(body, part) {
			t.Errorf("missing %q", part)
		}
	}
	if strings.Contains(body, "<h2></h2>") {
		t.Error("untitled groups must not render empty headings")
	}
	if strings.Count(body, `class="settings-icon"`) != 3 {
		t.Error("links, preferences and informational rows must share the icon slot")
	}
}

func TestHamburgerHasNoVisibleAppLabel(t *testing.T) {
	w := httptest.NewRecorder()
	if err := Render(w, Page{App: "Visible app label", Title: "Settings", Destinations: []Link{{Label: "Home", URL: "/"}}}); err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	start, end := strings.Index(body, "<header"), strings.Index(body, "</header>")
	if start < 0 || end < start {
		t.Fatal("missing header")
	}
	if strings.Contains(body[start:end], "Visible app label") {
		t.Error("header still renders the app name beside the hamburger")
	}
	if !strings.Contains(body[start:end], `aria-label="Destinations"`) {
		t.Error("hamburger lost its accessible name")
	}
}

func TestSearchClearMarkupForBothSearchModes(t *testing.T) {
	for _, targets := range []string{"", "#results"} {
		for _, query := range []string{"", "somewhere"} {
			w := httptest.NewRecorder()
			err := Render(w, Page{Main: true, Search: &Search{
				URL: "/places", ClearURL: "/places", Label: "Search places",
				Query: query, Targets: targets,
			}})
			if err != nil {
				t.Fatal(err)
			}
			body := w.Body.String()
			if !strings.Contains(body, `data-targets="`+targets+`"`) ||
				!strings.Contains(body, `method="get" action="/places" role="search"`) {
				t.Fatalf("targets %q: missing search fallback", targets)
			}
			start := strings.Index(body, `<a class="search-clear"`)
			if start < 0 {
				t.Fatal("missing search clear")
			}
			end := strings.Index(body[start:], `</a>`)
			if end < 0 {
				t.Fatal("unterminated search clear")
			}
			clear := body[start : start+end]
			tagEnd := strings.Index(clear, ">")
			if tagEnd < 0 {
				t.Fatal("unterminated search clear tag")
			}
			if strings.Contains(clear[:tagEnd], "hidden") != (query == "") {
				t.Errorf("targets %q query %q: unexpected clear visibility: %s", targets, query, clear)
			}
		}
	}
}

func TestLinkDownloadAttribute(t *testing.T) {
	w := httptest.NewRecorder()
	if err := Render(w, Page{Actions: []Link{{Label: "Export", URL: "/export", Download: true}}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), "download") {
		t.Fatal("download link is missing the download attribute")
	}
}

func TestCompactTitleRetainsOneSemanticHeading(t *testing.T) {
	w := httptest.NewRecorder()
	if err := Render(w, Page{Title: "Current view"}); err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	if !strings.Contains(body, `<div class="toolbar-title" aria-hidden="true"><span>Current view</span></div>`) {
		t.Fatal("missing compact contextual title")
	}
	if strings.Count(body, "<h1>Current view</h1>") != 1 {
		t.Fatal("title must retain one semantic h1")
	}
	css, err := files.ReadFile("assets/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), ".shell { position: sticky;") {
		t.Fatal("header must remain anchored")
	}
}

func TestPageTitleContextIsOptionalAndEscaped(t *testing.T) {
	for _, compact := range []bool{false, true} {
		w := httptest.NewRecorder()
		if err := Render(w, Page{Title: "Inbox", TitleSubtitle: `Account <one>`, CompactTitle: compact}); err != nil {
			t.Fatal(err)
		}
		body := w.Body.String()
		for _, part := range []string{
			`<div class="toolbar-leading">`,
			`class="toolbar-title" aria-hidden="true"><span>Inbox</span><small>Account &lt;one&gt;</small>`,
			`<p class="title-subtitle">Account &lt;one&gt;</p>`,
		} {
			if !strings.Contains(body, part) {
				t.Errorf("compact=%v: missing %q", compact, part)
			}
		}
		if strings.Count(body, "<h1") != 1 {
			t.Error("title context introduced duplicate headings")
		}
	}
	w := httptest.NewRecorder()
	if err := Render(w, Page{Title: "Inbox"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), `class="title-subtitle"`) || strings.Contains(w.Body.String(), "<small></small>") {
		t.Error("absent context must not reserve an empty subtitle line")
	}
}

func TestDetailToolbarUsesIconBackAndItsOwnActions(t *testing.T) {
	w := httptest.NewRecorder()
	err := Render(w, Page{Title: "Detail", Back: "/parent",
		Destinations: []Link{{Label: "Inherited destination", URL: "/other"}},
		Actions:      []Link{{Label: "Detail action", URL: "/detail/action"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, part := range []string{`href="/parent" aria-label="Back"`, `aria-label="More"`, `Detail action`} {
		if !strings.Contains(body, part) {
			t.Errorf("missing %q", part)
		}
	}
	if !strings.Contains(body, `class="popup destinations"`) || strings.Contains(body, `</svg> Back`) {
		t.Error("detail toolbar must retain destinations and an icon-only Back control")
	}
}

func TestGlassHasNoNamedTransitionAncestor(t *testing.T) {
	css, err := files.ReadFile("assets/app.css")
	if err != nil {
		t.Fatal(err)
	}
	text := string(css)
	if strings.Contains(text, ".shell { view-transition-name:") {
		t.Fatal("naming the shell isolates the tab bar backdrop from page content")
	}
	if !strings.Contains(text, ".tabs { view-transition-name: app-tabs; }") {
		t.Fatal("tab transition must be captured on the material itself")
	}
	if !strings.Contains(text, ".popup ul:not(.ui-navigation-list) { background-color: var(--glass-regular); }") {
		t.Fatal("text-heavy menus must retain regular material in more-translucent mode")
	}
}

func TestSettingsUseLinksSwitchesAndPlainInformation(t *testing.T) {
	w := httptest.NewRecorder()
	err := Render(w, Page{Settings: []SettingsGroup{{
		Title: "Appearance", Footer: "Help", Rows: []SettingsRow{
			{Label: "Destination", URL: "/settings/detail", Value: "Current"},
			{Toggle: &Toggle{ID: "images", Label: "Images", URL: "/change/images", On: true}},
			{Label: "Version", Value: "1"},
			{Slider: &Slider{ID: "material", Label: "Translucency", URL: "/change/material", Value: "1", Min: "0", Max: "2", Step: "1", Stops: []Option{{Value: "1", Label: "Balanced"}}}},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`href="/settings/detail"`, `role="switch"`, `for="images"`, `>Apply</button>`, `settings-footer`, `type="range"`, `aria-valuetext="Balanced"`} {
		if !strings.Contains(w.Body.String(), part) {
			t.Errorf("missing %q", part)
		}
	}
}
