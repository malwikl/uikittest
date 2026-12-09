package main

import (
	"net/http"
	"net/url"

	"github.com/malwikl/uikittest/ui"
)

func rvalues(b browse) url.Values {
	values := b.values()
	if b.section == "home" {
		values.Set("from", "home")
	}
	return values
}

func editPage(s state, item place, b browse, problems map[string]string, message string) ui.Page {
	p := shell(s, b, item.ID, false)
	p.Depth = 2
	p.Title, p.Back = "Edit Place", b.detailURL(item.ID)
	form := addForm(b, item.Name, item.Category, item.Notes, problems, message)
	form.ID, form.Title, form.Submit = "edit-place", "Place details", "Save"
	form.URL, form.CancelURL = b.command("edit", "", "").URL, p.Back
	form.Hidden = map[string]string{"id": item.ID}
	p.Forms = []ui.Form{*form}
	return p
}

func (a app) edit(w http.ResponseWriter, r *http.Request) {
	s := a.store.snapshot()
	item, ok := s.find(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	b := contextFrom(r.URL.Query().Get("from"), r.URL.Query())
	if b.section == "settings" {
		b = browse{section: "explore"}
	}
	render(w, http.StatusOK, editPage(s, item, b, nil, ""))
}
