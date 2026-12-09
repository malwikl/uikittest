package ui

import (
	"html/template"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestToolbarSlotsDoNotDependOnContentLayout(t *testing.T) {
	app := template.Must(template.New("extra-actions").Funcs(template.FuncMap{
		"timerLabel": func() string { return "Timer" },
	}).Parse(`<button type="button" id="custom-timer">{{timerLabel}}</button>`))
	renderer, err := NewRendererWithFuncs(app, template.FuncMap{"timerLabel": func() string { return "Timer" }})
	if err != nil {
		t.Fatal(err)
	}
	var baseline string
	for _, narrow := range []bool{false, true} {
		for _, compactTitle := range []bool{false, true} {
			w := httptest.NewRecorder()
			err := renderer.Render(w, Page{Main: true, Narrow: narrow, CompactTitle: compactTitle,
				Title: "Same framework header", Toolbar: "extra-actions",
				Destinations: []Link{{Label: "Home", URL: "/"}},
				ToolbarLinks: []Link{{Label: "Add", URL: "/new", Icon: "add", Class: "control", HideLabel: true}},
				ToolbarMenus: []Menu{{Label: "Import", Icon: "add", Links: []Link{{Label: "From file", URL: "/import"}}}},
				Search:       &Search{URL: "/", Label: "Search"},
			})
			if err != nil {
				t.Fatal(err)
			}
			body := w.Body.String()
			start, end := strings.Index(body, `<header class="shell">`), strings.Index(body, "</header>")
			if start < 0 || end < 0 {
				t.Fatal("framework header missing")
			}
			header := body[start:end]
			if baseline == "" {
				baseline = header
			} else if header != baseline {
				t.Fatalf("content layout changed toolbar markup: narrow=%v compactTitle=%v", narrow, compactTitle)
			}
			if strings.Count(header, `id="custom-timer"`) != 1 || !strings.Contains(header, "data-toolbar-overflow") {
				t.Fatal("custom action or shared overflow missing")
			}
		}
	}
}

func TestHeaderRailAndWideGradientAreFrameworkOwned(t *testing.T) {
	css, err := files.ReadFile("assets/app.css")
	if err != nil {
		t.Fatal(err)
	}
	text := string(css)
	for _, want := range []string{
		"--header-width: 70rem", "max-inline-size: var(--header-width)",
		"mask-image: linear-gradient", ".js .shell::before { opacity: 1; }",
		"--header-fade: 3.5rem", "rgb(0 0 0 / 65%)", "rgb(0 0 0 / 15%)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing header layout rule %q", want)
		}
	}
	page, _ := files.ReadFile("templates/page.html")
	if !strings.Contains(string(page), `{{template "toolbar" .}}`) || strings.Contains(string(page), `<div class="toolbar"`) {
		t.Fatal("shell must delegate placement to the shared toolbar component")
	}
}

func TestPrimaryTabsRemainAvailableInDetailViews(t *testing.T) {
	for _, main := range []bool{false, true} {
		w := httptest.NewRecorder()
		if err := Render(w, Page{Main: main, Title: "Current item", Back: "/",
			Tabs: []Link{
				{ID: "recipes", Label: "Recipes", URL: "/", Active: true},
				{ID: "cookbooks", Label: "Cookbooks", URL: "/cookbooks"},
				{ID: "settings", Label: "Settings", URL: "/settings"},
			},
		}); err != nil {
			t.Fatal(err)
		}
		if strings.Count(w.Body.String(), `data-ui-tab=`) != 3 {
			t.Fatalf("main=%v: navigation must not hide unselected sections", main)
		}
	}
}

func TestFrameworkOwnsAdaptiveTabAndPaneComposition(t *testing.T) {
	for path, parts := range map[string][]string{
		"assets/toolbar.css": {
			".shell[data-tabs-inline] > .tabs", "left: 50%", ".search:not([open])",
			"inset-block-end: auto", "min-block-size: calc(var(--ui-tabbar-height, var(--target)) + .5rem)",
			"transform: translate(-50%, -50%)",
		},
		"assets/toolbar.js": {
			`toggleAttribute("data-tabs-inline", inlineTabs)`, "const minimumActions",
			"tabRight + gap", "if (tabs) new ResizeObserver(schedule).observe(tabs)",
			`setProperty("--ui-tabbar-height"`,
		},
		"assets/list.css": {
			"body[data-ui-header-underlap] > main", "margin-block-start: calc(-1 * var(--header-height))",
			"block-size: var(--header-height)", "scroll-padding-block-start:",
		},
	} {
		data, err := files.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			if !strings.Contains(string(data), part) {
				t.Errorf("%s: missing framework composition rule %q", path, part)
			}
		}
	}
}

func TestToolbarDoesNotRenderEmptyDestinationControl(t *testing.T) {
	w := httptest.NewRecorder()
	if err := Render(w, Page{Title: "Detail", Back: "/parent"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), `class="popup destinations"`) {
		t.Fatal("an omitted destination model must not produce an empty category button")
	}
	if !strings.Contains(w.Body.String(), `data-ui-back`) {
		t.Fatal("omitting destinations must retain Back")
	}
}
