package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSwipeoutAssets(t *testing.T) {
	for _, path := range []string{"/swipeout.js", "/swipeout.css", "/dialog.js", "/dialog.css", "/refresh.js", "/refresh.css", "/overlay.js", "/overlay.css", "/navigation.css", "/list.js", "/list.css", "/fields.css", "/toolbar.js", "/toolbar.css"} {
		w := httptest.NewRecorder()
		Assets().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		if path == "/swipeout.js" {
			for _, feature := range []string{"data-swipeout-overswipe", "overswipe.click()", "pointercancel", "Escape"} {
				if !strings.Contains(w.Body.String(), feature) {
					t.Errorf("swipeout script missing %q", feature)
				}
			}
		}
	}
}

func TestInteractionAssetsHaveNoApplicationPolicy(t *testing.T) {
	for _, file := range []string{"swipeout.js", "dialog.js", "refresh.js", "overlay.js", "list.js", "toolbar.js", "navigation.js"} {
		data, err := files.ReadFile("assets/" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, applicationText := range []string{"/cookbooks", "/recipes", "/places", "timer-panel"} {
			if strings.Contains(string(data), applicationText) {
				t.Errorf("%s contains application policy %q", file, applicationText)
			}
		}
	}
}
