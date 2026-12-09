package ui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRefreshOptInAndLabels(t *testing.T) {
	r, err := NewRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		refresh *Refresh
		wants   []string
	}{
		{name: "disabled"},
		{name: "defaults", refresh: &Refresh{}, wants: []string{
			"data-pull-to-refresh", `data-refresh-pull="Pull to refresh"`,
			`data-refresh-release="Release to refresh"`, `data-refresh-button>Refresh</button>`,
			`role="status"`, `class="ui-refresh-content"`,
		}},
		{name: "translated", refresh: &Refresh{Label: "Aktualisieren", Pull: `<Ziehen>`, Release: "Loslassen", Busy: "Lädt", Error: "Fehler"}, wants: []string{
			`data-refresh-pull="&lt;Ziehen&gt;"`, `data-refresh-release="Loslassen"`,
			`data-refresh-busy="Lädt"`, `data-refresh-error="Fehler"`, `data-refresh-button>Aktualisieren</button>`,
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			if err := r.Render(w, Page{Refresh: test.refresh}); err != nil {
				t.Fatal(err)
			}
			body := w.Body.String()
			if test.refresh == nil && strings.Contains(body, "data-pull-to-refresh") {
				t.Fatal("pull-to-refresh enabled without opt-in")
			}
			for _, want := range test.wants {
				if !strings.Contains(body, want) {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
}
