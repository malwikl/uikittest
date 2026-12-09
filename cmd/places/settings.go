package main

import (
	"net/http"

	"github.com/malwikl/uikittest/ui"
)

func materialValue(s state) string {
	if s.Opaque {
		return "2"
	}
	if s.MoreTranslucent {
		return "0"
	}
	return "1"
}

func accentValue(s state) string {
	if ui.ValidAccent(s.Accent) {
		return s.Accent
	}
	return "blue"
}

func defaultCategory(s state) string {
	if s.DefaultCategory != "" {
		return s.DefaultCategory
	}
	return categories[0]
}

func categoryOptions() []ui.Option {
	var options []ui.Option
	for _, category := range categories {
		options = append(options, ui.Option{Value: category, Label: category})
	}
	return options
}

func defaultsPage(s state, value, problem string) ui.Page {
	p := shell(s, browse{section: "settings"}, "", false)
	p.Title, p.Back = "New place defaults", "/settings"
	p.CompactTitle = true
	p.Forms = []ui.Form{{
		ID: "defaults-form", Title: "Default category", URL: "/change/defaults?from=settings", CancelURL: "/settings", Submit: "Save",
		Description: "Used for new places. Existing places won’t change.",
		Groups: []ui.FieldGroup{{Title: "Category", Fields: []ui.Field{
			{Name: "category", Label: "Default category", Kind: "radio", ChoiceStyle: "checkmark", HideLabel: true, Value: value, Options: categoryOptions(), Required: true, Error: problem},
		}}},
	}}
	return p
}

func (a app) defaults(w http.ResponseWriter, r *http.Request) {
	s := a.store.snapshot()
	render(w, http.StatusOK, defaultsPage(s, defaultCategory(s), ""))
}

func (a app) components(w http.ResponseWriter, r *http.Request) {
	p := shell(a.store.snapshot(), browse{section: "settings"}, "", false)
	p.Title, p.Back = "Components", "/settings"
	p.CompactTitle = true
	p.Content = "component-gallery"
	p.Scripts = append(p.Scripts, "/gallery.js")
	p.Notice = "Interactive examples only. Nothing here is saved or uploaded. Password and attachment infrastructure is intentionally not included."
	p.Dialogs = []ui.Dialog{
		{ID: "gallery-delete", Trigger: "Deletion confirmation", Title: "Delete example cookbook?", Message: "This is a preview. No cookbook or recipe will be deleted.", Actions: []ui.DialogAction{
			{Label: "Cancel", Role: "cancel"}, {Label: "Delete", Role: "destructive", Value: "delete"},
		}},
		{ID: "gallery-error", Trigger: "Error alert", Title: "Couldn’t Load Messages", Message: "This is an example error. Try Again demonstrates the recovery action without making a request.", Actions: []ui.DialogAction{
			{Label: "Cancel", Role: "cancel"}, {Label: "Try Again", Value: "retry"},
		}},
		{ID: "gallery-actions", Kind: "actions", Trigger: "Action sheet", Title: "Choose an example action", Actions: []ui.DialogAction{
			{Label: "Archive", Value: "archive"}, {Label: "Delete", Role: "destructive", Value: "delete"}, {Label: "Cancel", Role: "cancel"},
		}},
		{ID: "gallery-edit", Kind: "sheet", Trigger: "Edit cookbook sheet", Form: &ui.Form{
			ID: "gallery-cookbook", Title: "Edit Cookbook", URL: "/settings/components", CancelURL: "/settings/components", Submit: "Save", SubmitDisabled: true,
			Description: "Example only. Change a field, then try Cancel, Escape, an outside click, or a downward touch gesture on the title.",
			Fields: []ui.Field{
				{Name: "name", Label: "Name", Value: "Weeknight Meals", Required: true, MaxLength: 80},
				{Name: "description", Label: "Description", Kind: "textarea", Value: "Quick dinners for busy evenings", MaxLength: 800},
			},
		}},
	}
	p.Forms = []ui.Form{{
		ID: "gallery", Title: "Entry controls", Submit: "Try validation", SubmitDisabled: true, Untracked: true,
		Description: "Production components with native platform input behavior.",
		Groups: []ui.FieldGroup{
			{Title: "Text and labels", Fields: []ui.Field{
				{Name: "name", Label: "Name", Placeholder: "Your name", Required: true, MaxLength: 80, Hint: "Enter the name you’d like to use.", Autocomplete: "name"},
				{Name: "email", Label: "Email", Placeholder: "Email address", Kind: "email", Autocomplete: "email", InputMode: "email"},
				{Name: "url", Label: "Website", Placeholder: "example.com", Kind: "url", InputMode: "url"},
				{Name: "phone", Label: "Phone", Placeholder: "Phone number", Kind: "tel", Autocomplete: "tel"},
				{Name: "search", Label: "Search", Placeholder: "Search text", Kind: "search"},
				{Name: "notes", Label: "Long text", Placeholder: "Add a note…", Kind: "textarea", MaxLength: 800, Hint: "Optional. Up to 800 characters."},
			}},
			{Title: "Selection", Fields: []ui.Field{
				{Name: "category", Label: "Dropdown", Kind: "select", Value: "Other", Options: categoryOptions()},
				{Name: "choice", Label: "Single choice", Kind: "radio", Value: "walking", Options: []ui.Option{{Value: "walking", Label: "Walking"}, {Value: "cycling", Label: "Cycling"}}},
				{Name: "features", Label: "Multiple choices", Kind: "checkboxes", Options: []ui.Option{{Value: "seating", Label: "Seating", Selected: true}, {Value: "shelter", Label: "Shelter"}}},
				{Name: "confirm", Label: "Include in this example", Kind: "checkbox"},
				{Name: "switch", Label: "Example preference", Kind: "switch", Checked: true, Hint: "This gallery switch does not save a preference."},
			}},
			{Title: "Values and dates", Help: "Dates and times in this example are local values, not UTC timestamps.", Fields: []ui.Field{
				{Name: "count", Label: "Number of visits", Kind: "number", Value: "1", Min: "0", Max: "100", Step: "1", InputMode: "numeric"},
				{Name: "distance", Label: "Distance (km)", Kind: "range", Value: "5", Min: "0", Max: "20", Step: "1", Hint: "Use arrow keys for precise increments."},
				{Name: "date", Label: "Visit date", Kind: "date"},
				{Name: "time", Label: "Visit time", Kind: "time"},
			}},
			{Title: "Control states", Fields: []ui.Field{
				{Name: "readonly", Label: "Read-only value", Value: "Provided by the application", ReadOnly: true},
				{Name: "disabled", Label: "Unavailable", Value: "Not available in this example", Disabled: true, Hint: "Disabled controls are not submitted."},
				{Name: "error", Label: "Validation example", Value: "Needs correction", Error: "Example error. Your entered value is preserved.", Hint: "The error is associated with this field."},
			}},
		},
	}}
	render(w, http.StatusOK, p)
}
