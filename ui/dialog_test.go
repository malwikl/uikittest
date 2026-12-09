package ui

import (
	"html"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTabBadges(t *testing.T) {
	for _, tc := range []struct {
		badge Badge
		text  string
	}{
		{Badge{Count: 0}, ""},
		{Badge{Count: -1}, ""},
		{Badge{Count: 1}, "1"},
		{Badge{Count: 99}, "99"},
		{Badge{Count: 100}, "99+"},
		{Badge{Attention: true}, "!"},
	} {
		t.Run(tc.badge.Text(), func(t *testing.T) {
			w := httptest.NewRecorder()
			p := Page{Main: true, Tabs: []Link{{ID: "messages", Label: "Messages", URL: "/messages", Badge: &tc.badge}}}
			if err := Render(w, p); err != nil {
				t.Fatal(err)
			}
			body := w.Body.String()
			if (tc.text != "") != strings.Contains(body, `class="ui-tab-badge"`) {
				t.Fatal("incorrect badge visibility")
			}
			if tc.text != "" && !strings.Contains(html.UnescapeString(body), `aria-hidden="true">`+tc.text+`</span>`) {
				t.Fatal("incorrect badge text")
			}
			if !strings.Contains(body, `data-ui-tab="messages"`) || !strings.Contains(body, `class="ui-tab-label">Messages`) {
				t.Fatal("missing stable tab/label hooks")
			}
		})
	}
}

func TestBadgeAccessibleCountAndEscaping(t *testing.T) {
	w := httptest.NewRecorder()
	p := Page{Main: true, Tabs: []Link{{ID: "messages", Label: "Messages", URL: "/messages", Badge: &Badge{Count: 123}}}}
	if err := Render(w, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), "123 unread items") {
		t.Fatal("accessible count was capped")
	}
	p.Tabs[0].Badge.Label = `<script>alert(1)</script>`
	w = httptest.NewRecorder()
	if err := Render(w, p); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), `<script>alert`) {
		t.Fatal("unescaped badge description")
	}
}

func TestDialogFallbacksAndActionOwnership(t *testing.T) {
	w := httptest.NewRecorder()
	p := Page{Dialogs: []Dialog{
		{ID: "delete", Trigger: "Delete item", Title: `Delete <item>?`, Message: "Cannot be undone.", Actions: []DialogAction{
			{Label: "Cancel", Role: "cancel"},
			{Label: "Delete", Role: "destructive", URL: "/items/delete", Hidden: map[string]string{"csrf": "token"}},
		}},
		{ID: "choices", Kind: "actions", Trigger: "Choose", Title: "Choose an action"},
		{ID: "editor", Kind: "sheet", Trigger: "Edit", Form: &Form{ID: "edit", Title: "Edit item", URL: "/items/edit", CancelURL: "/items", Submit: "Save"}},
	}}
	if err := Render(w, p); err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, part := range []string{
		`<details data-ui-dialog`, `<summary>Delete item</summary>`,
		`id="delete" data-ui-dialog-content class="ui-confirmation"`,
		`aria-labelledby="delete-title"`, `aria-describedby="delete-message"`,
		`Delete &lt;item&gt;?`, `data-ui-cancel autofocus`,
		`method="post" action="/items/delete"`, `name="csrf" value="token"`,
		`class="ui-confirmation-destructive"`, `class="ui-action-sheet"`,
		`id="editor" data-ui-dialog-content class="ui-sheet" aria-labelledby="edit-title"`,
		`action="/items/edit"`, `data-cancel href="/items"`,
	} {
		if !strings.Contains(body, part) {
			t.Errorf("missing %q", part)
		}
	}
}

func TestActionRowsDoNotInheritAlertFlexSizing(t *testing.T) {
	css, err := files.ReadFile("assets/dialog.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{
		".ui-action-sheet .ui-confirmation-actions button {",
		"flex: 0 0 auto; inline-size: 100%; min-block-size: 52px;",
		"order: 2; margin-block-start: .75rem;",
	} {
		if !strings.Contains(string(css), rule) {
			t.Errorf("missing compact action-sheet rule %q", rule)
		}
	}
}
