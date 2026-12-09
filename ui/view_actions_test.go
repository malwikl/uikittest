package ui

import (
	"html/template"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestViewActionsReplaceRatherThanMerge(t *testing.T) {
	r, err := NewRenderer(template.Must(template.New("view-controls").Parse(`<span id="view-control">{{.Data}}</span>`)))
	if err != nil {
		t.Fatal(err)
	}
	for _, controls := range []*ViewActions{
		{Links: []Link{{Label: "Cook", URL: "/cook"}}, Template: "view-controls"},
		{},
	} {
		w := httptest.NewRecorder()
		err := r.Render(w, Page{
			Main: true, Data: "view data",
			Actions:      []Link{{Label: "Legacy", URL: "/legacy"}},
			ToolbarLinks: []Link{{Label: "Inherited", URL: "/inherited"}},
			LeadingMenus: []Menu{{Label: "Categories", Links: []Link{{Label: "Dinner", URL: "/dinner"}}}},
			Toolbar:      "missing-legacy-template",
			Search:       &Search{Label: "Inherited search", URL: "/search"},
			ViewActions:  controls,
		})
		if err != nil {
			t.Fatal(err)
		}
		body := w.Body.String()
		for _, unwanted := range []string{"/legacy", "/inherited", "/dinner", "/search"} {
			if strings.Contains(body, unwanted) {
				t.Errorf("view inherited %q", unwanted)
			}
		}
		if controls.Template != "" && !strings.Contains(body, `id="view-control">view data`) {
			t.Error("view action template not rendered")
		}
		if controls.Template == "" && (strings.Contains(body, `id="view-control"`) || strings.Contains(body, `href="/cook"`)) {
			t.Error("empty view retained controls from the previous render")
		}
	}
}

func TestViewActionSearchIsExplicitNotInferredFromMain(t *testing.T) {
	r, err := NewRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if err := r.Render(w, Page{ViewActions: &ViewActions{Search: &Search{Label: "Explicit search", URL: "/find"}}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), `action="/find"`) {
		t.Error("explicit view search was hidden because Main was false")
	}
}
