package ui

import (
	"html/template"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApplicationComposition(t *testing.T) {
	r, err := NewRenderer(template.Must(template.New("article").Parse(
		`<article id="application">{{.Data}}{{template "field" (.Form.Field (index .Form.Fields 0))}}</article>`)))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		err = r.Render(w, Page{Language: "de", Section: "inventory", Depth: 2,
			Content: "article", Data: `<script>unsafe</script>`,
			Form: &Form{ID: "custom", Fields: []Field{{Name: "title", Label: "Title"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`lang="de"`, `data-section="inventory"`, `data-depth="2"`, `id="application"`, `&lt;script&gt;`, `id="custom-title"`} {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("missing %s", want)
			}
		}
		if strings.Contains(w.Body.String(), "Edit Place") {
			t.Error("demo wording leaked")
		}
	}
}

func TestCompositionRejectsMissingAndReservedTemplates(t *testing.T) {
	if _, err := NewRenderer(template.Must(template.New("page").Parse("override"))); err == nil {
		t.Fatal("reserved shell template accepted")
	}
	r, err := NewRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Render(httptest.NewRecorder(), Page{Content: "missing"}); err == nil {
		t.Fatal("unknown application template accepted")
	}
}

func TestFrameworkNavigationHasNoDemoRoutes(t *testing.T) {
	js, err := files.ReadFile("assets/navigation.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/places", "/explore", "/settings"} {
		if strings.Contains(string(js), path) {
			t.Errorf("demo route %s remains", path)
		}
	}
}

func TestDensityAndAccentComposition(t *testing.T) {
	r, err := NewRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if err := r.Render(w, Page{Compact: true, Accent: "purple"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`data-density="compact"`, `data-accent="purple"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
	w = httptest.NewRecorder()
	if err := r.Render(w, Page{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "data-density") || strings.Contains(w.Body.String(), "data-accent") {
		t.Fatal("appearance defaults changed")
	}
	for _, option := range AccentOptions() {
		if !ValidAccent(option.Value) {
			t.Errorf("invalid palette option %q", option.Value)
		}
	}
	if ValidAccent("red; background:url(evil)") {
		t.Fatal("invalid accent accepted")
	}
}
