package ui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGroupedDestinations(t *testing.T) {
	r, err := NewRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := Page{
		Labels:       Labels{Destinations: "Library destinations"},
		Destinations: []Link{{Label: "Legacy destination", URL: "/legacy"}},
		DestinationGroups: []NavigationGroup{
			{Title: "Library <one>", Links: []Link{
				{Label: "All & everything", URL: "/all", Current: true},
				{Label: "Recent", URL: "/recent", Icon: "clock", Active: true},
			}},
			{Title: "Empty group"},
			{Title: "Categories", Links: []Link{{Label: "Uncategorized", URL: "/uncategorized"}}},
		},
	}
	for _, render := range []struct {
		name string
		fn   func(*httptest.ResponseRecorder, Page) error
	}{
		{"legacy", func(w *httptest.ResponseRecorder, p Page) error {
			// Keep the shared legacy template unexecuted so later tests can clone it.
			tmpl, err := pages.Clone()
			if err != nil {
				return err
			}
			return tmpl.ExecuteTemplate(w, "page", p)
		}},
		{"composed", func(w *httptest.ResponseRecorder, p Page) error { return r.Render(w, p) }},
	} {
		t.Run(render.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			if err := render.fn(w, p); err != nil {
				t.Fatal(err)
			}
			body := w.Body.String()
			for _, want := range []string{
				`href="/ui/navigation.css"`,
				`class="ui-navigation" data-ui-popover-panel aria-label="Library destinations"`,
				`<h2>Library &lt;one&gt;</h2>`, `All &amp; everything`,
				`aria-current="page"`, `class="selected"`, `/ui/icons.svg#clock`,
				`<h2>Categories</h2>`, `href="/uncategorized"`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("missing %q", want)
				}
			}
			if strings.Contains(body, "Legacy destination") || strings.Contains(body, "Empty group") {
				t.Error("grouped destinations must replace flat destinations and omit empty groups")
			}
			if strings.Count(body, `class="ui-navigation-list"`) != 2 {
				t.Error("expected one transparent list per non-empty group")
			}
		})
	}
}

func TestFlatDestinationsRetainLinkBehavior(t *testing.T) {
	r, err := NewRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if err := r.Render(w, Page{Destinations: []Link{
		{Label: "Existing link", URL: "/existing", Current: true, OpensForm: true},
	}}); err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, want := range []string{`class="ui-navigation-list"`, `href="/existing"`, `aria-current="page"`, `data-sheet`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, `class="ui-navigation-group"`) {
		t.Error("flat destinations should not reserve section heading space")
	}
}

func TestNavigationGroupsCanRenderWithoutShell(t *testing.T) {
	r, err := NewRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if err := r.RenderTemplate(w, "navigation-groups", []NavigationGroup{
		{Links: []Link{{Label: "Untitled group", URL: "/plain"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "<h2>") || !strings.Contains(w.Body.String(), `href="/plain"`) {
		t.Fatal("untitled groups must render links without an empty heading")
	}
}

func TestNavigationListsDoNotOwnPopupMaterial(t *testing.T) {
	data, err := files.ReadFile("assets/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), ".popup ul {") || strings.Contains(string(data), ".popup ul,") {
		t.Fatal("popup surface selectors must exclude nested navigation lists")
	}
	data, err = files.ReadFile("assets/navigation.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		".ui-navigation-list { margin: 0; padding: 0; background: transparent; }",
		"min-block-size: var(--target)", "color: var(--text)",
		"color-mix(in srgb, var(--accent) 12%, var(--surface))",
		"[aria-current=page]", ":focus-visible", "prefers-contrast: more",
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("missing navigation treatment %q", want)
		}
	}
}

func TestNavigationGroupHeadingsHaveVisibleHierarchy(t *testing.T) {
	data, err := files.ReadFile("assets/navigation.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	start := strings.Index(css, ".ui-navigation-group > h2 {")
	if start < 0 {
		t.Fatal("missing navigation group heading styles")
	}
	heading, _, found := strings.Cut(css[start:], "}")
	if !found {
		t.Fatal("unterminated navigation group heading styles")
	}
	for _, want := range []string{
		"margin: .5rem .75rem .375rem",
		"color: var(--text)",
		"font-size: calc(1.0625rem * var(--ui-text-scale, 1))",
		"font-weight: 700",
		"overflow-wrap: anywhere",
	} {
		if !strings.Contains(heading, want) {
			t.Errorf("missing heading treatment %q", want)
		}
	}
	if !strings.Contains(css, ".ui-navigation-group + .ui-navigation-group { margin-block-start: 1.25rem; }") {
		t.Error("navigation groups need clear separation")
	}
}
