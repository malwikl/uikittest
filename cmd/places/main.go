package main

import (
	"crypto/rand"
	"embed"
	"errors"
	"flag"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/malwikl/uikittest/ui"
)

//go:embed public/*
var public embed.FS

//go:embed templates/*.html
var views embed.FS

var renderer = func() *ui.Renderer {
	r, err := ui.NewRenderer(template.Must(template.ParseFS(views, "templates/*.html")))
	if err != nil {
		panic(err)
	}
	return r
}()

var sections = []ui.Link{
	{Label: "Home", URL: "/", Icon: "home-filled"},
	{Label: "Explore", URL: "/explore", Icon: "explore-filled"},
	{Label: "Settings", URL: "/settings", Icon: "settings-filled"},
}

type app struct{ store *store }

type browse struct {
	section, query string
	savedOnly      bool
}

func contextFrom(section string, values url.Values) browse {
	if section != "home" && section != "settings" {
		section = "explore"
	}
	query := strings.TrimSpace(values.Get("q"))
	if utf8.RuneCountInString(query) > 160 {
		query = string([]rune(query)[:160])
	}
	return browse{section, query, section == "explore" && values.Get("filter") == "saved"}
}

func (b browse) path() string {
	if b.section == "home" {
		return "/"
	}
	return "/" + b.section
}

func (b browse) values() url.Values {
	values := make(url.Values)
	if b.query != "" {
		values.Set("q", b.query)
	}
	if b.savedOnly {
		values.Set("filter", "saved")
	}
	return values
}

func (b browse) withQuery(query string) browse {
	b.query = query
	return b
}

func address(path string, values url.Values) string {
	if len(values) == 0 {
		return path
	}
	return path + "?" + values.Encode()
}

func (b browse) url() string { return address(b.path(), b.values()) }

func (b browse) detailURL(id string) string {
	values := b.values()
	if b.section == "home" {
		values.Set("from", "home")
	}
	return address("/places/"+url.PathEscape(id), values)
}

func (b browse) command(operation, id, label string) ui.Command {
	values := b.values()
	values.Set("from", b.section)
	return ui.Command{Label: label, URL: address("/change/"+operation, values), Value: id}
}

func shell(s state, b browse, current string, main bool) ui.Page {
	p := ui.Page{App: "Saved Places", Main: main, Manifest: "/manifest.webmanifest", TouchIcon: "/icon-180.png", Script: "/pwa.js", Opaque: s.Opaque}
	p.Background = "/nature.jpg"
	p.Section = b.section
	if main && b.section != "settings" {
		p.Refresh = &ui.Refresh{}
	}
	if !main {
		p.Depth = 1
	}
	if b.section == "settings" {
		p.Background = ""
		p.Narrow = true
	}
	p.MoreTranslucent = s.MoreTranslucent && !s.Opaque
	p.HideTabLabels = s.HideTabLabels
	p.Compact, p.Accent = s.Compact, accentValue(s)
	for _, tab := range sections {
		tab.ID = strings.Trim(tab.URL, "/")
		tab.Active = tab.URL == b.path()
		tab.Current = main && tab.Active
		if tab.Active && main {
			p.Title = tab.Label
		}
		if tab.Active {
			tab.URL = b.url()
		}
		p.Tabs = append(p.Tabs, tab)
	}
	destination := b
	if b.section == "settings" {
		destination = browse{section: "explore"}
	}
	var destinations []ui.Link
	for _, item := range s.places() {
		destinations = append(destinations, ui.Link{
			Label: item.Name, URL: destination.detailURL(item.ID), Current: item.ID == current, Active: item.ID == current,
		})
	}
	p.DestinationGroups = []ui.NavigationGroup{{Title: "Places", Links: destinations}}
	return p
}

func rows(s state, b browse, current string, editable bool) []ui.Row {
	var result []ui.Row
	for _, item := range s.places() {
		saved := s.Saved[item.ID]
		if (b.section == "home" || b.savedOnly) && !saved {
			continue
		}
		text := strings.ToLower(item.Name + " " + item.Category + " " + item.Notes)
		if !strings.Contains(text, strings.ToLower(b.query)) {
			continue
		}
		row := ui.Row{Title: item.Name, Subtitle: item.Category, URL: b.detailURL(item.ID), Current: current == item.ID, ID: item.ID}
		if s.Thumbnails {
			row.Icon = item.icon()
		}
		if editable {
			command := b.command("save", item.ID, "Save")
			if saved {
				command = b.command("remove", item.ID, "Remove from Saved")
			}
			row.Commands = []ui.Command{command}
		}
		result = append(result, row)
	}
	return result
}

type feedback struct{ operation, id, message string }

func mainPage(s state, b browse, f feedback, offline bool) ui.Page {
	p := shell(s, b, "", true)
	if offline {
		p.Notice = "You’re offline. Public places are available to browse. Reconnect for your saved places, settings, and changes."
	}
	if b.section == "settings" {
		if !offline {
			p.Settings = []ui.SettingsGroup{
				{Title: "Appearance", Footer: "Preferences save automatically.", FallbackFooter: "Without JavaScript, choose Apply for each preference.", Rows: []ui.SettingsRow{
					{Toggle: &ui.Toggle{ID: "thumbnails", Label: "Show thumbnails", URL: b.command("thumbnails", "", "").URL, On: s.Thumbnails}},
					{Toggle: &ui.Toggle{ID: "tab-labels", Label: "Show tab labels", URL: b.command("tab-labels", "", "").URL, On: !s.HideTabLabels}},
					{Toggle: &ui.Toggle{ID: "compact", Label: "Compact spacing", URL: b.command("compact", "", "").URL, On: s.Compact}},
					{Select: &ui.Selection{ID: "accent", Label: "Accent color", URL: b.command("accent", "", "").URL, Value: accentValue(s), Options: ui.AccentOptions()}},
					{Slider: &ui.Slider{ID: "material", Label: "Translucency", URL: b.command("material", "", "").URL, Value: materialValue(s), Min: "0", Max: "2", Step: "1",
						Hint:  "Adjust the appearance of navigation controls. System accessibility settings take priority.",
						Stops: []ui.Option{{Value: "0", Label: "More translucent"}, {Value: "1", Label: "Balanced"}, {Value: "2", Label: "Reduced"}},
					}},
				}},
				{Title: "New places", Footer: "Choose the category preselected when adding a place.", Rows: []ui.SettingsRow{
					{Label: "Default category", Value: defaultCategory(s), URL: "/settings/defaults", Icon: "pin"},
				}},
				{Title: "About", Rows: []ui.SettingsRow{
					{Label: "Components", Description: "Forms, selection, and control states", URL: "/settings/components", Icon: "settings"},
					{Label: "Saved Places", Value: "Local Go PWA"},
				}},
			}
			p.Notice = f.message
		}
		return p
	}
	p.Heading = "Places"
	if !offline {
		clear := b.withQuery("").url()
		fields := make(map[string]string)
		if b.savedOnly {
			fields["filter"] = "saved"
		}
		p.Search = &ui.Search{URL: b.path(), Query: b.query, ClearURL: clear, Label: "Search places", Fields: fields}
		formURL := b.values()
		formURL.Set("add", "1")
		p.Actions = []ui.Link{{Label: "Add Place", URL: address(b.path(), formURL), Icon: "add", Priority: true, OpensForm: true}}
		p.Form = addForm(b, "", defaultCategory(s), "", nil, "")
		if b.section == "explore" {
			p.SegmentLabel = "Filter places"
			all, saved := b, b
			all.savedOnly, saved.savedOnly = false, true
			p.Segments = []ui.Link{
				{Label: "All", URL: all.url(), Active: !b.savedOnly, Current: !b.savedOnly},
				{Label: "Saved", URL: saved.url(), Active: b.savedOnly, Current: b.savedOnly},
			}
		}
	}
	p.Rows = rows(s, b, "", !offline)
	if len(p.Rows) == 0 {
		if b.query != "" {
			p.Empty = "No places match your search."
			p.EmptyLink = &ui.Link{Label: "Clear search", URL: b.withQuery("").url(), ClearsSearch: true}
		} else {
			p.Empty = "No saved places yet."
			p.EmptyLink = &ui.Link{Label: "Explore places", URL: "/explore"}
		}
	}
	if f.message != "" {
		p.Notice = f.message
	}
	var undo *ui.Command
	if (f.operation == "remove" || f.operation == "undo") && !s.Saved[f.id] {
		command := b.command("undo", f.id, "Undo")
		undo = &command
	}
	for i := range p.Rows {
		row := &p.Rows[i]
		if f.id != "" && row.ID == f.id {
			row.Feedback, p.Notice = f.message, ""
			if undo != nil {
				row.Commands = append(row.Commands, *undo)
			}
			return p
		}
	}
	p.NoticeCommand = undo
	return p
}

func addForm(b browse, name, category, notes string, problems map[string]string, message string) *ui.Form {
	return &ui.Form{
		ID:    "place-form",
		Title: "Add Place", URL: b.command("add", "", "").URL, CancelURL: b.url(), Submit: "Add", Error: message,
		Fields: []ui.Field{
			{Name: "name", Label: "Name", Value: name, Required: true, MaxLength: 80, Autocomplete: "off", Error: problems["name"], Hint: "A recognizable name, up to 80 characters."},
			{Name: "category", Label: "Category", Kind: "select", Value: category, Options: categoryOptions(), Required: true, Error: problems["category"]},
			{Name: "notes", Label: "Notes (optional)", Value: notes, Kind: "textarea", MaxLength: 800, Hint: "Directions, favorite details, or things to remember. Up to 800 characters.", Error: problems["notes"]},
		},
	}
}

func render(w http.ResponseWriter, status int, p ui.Page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	p.Content = "places-content"
	p.Labels.Destinations = "Detail destinations"
	if p.Search != nil {
		p.Search.Targets = "main;.priority;.more ul;.destinations ul;#sheet form"
		p.Search.CountSelector = "#results .row"
	}
	if err := renderer.Render(w, p); err != nil {
		log.Printf("render: %v", err)
	}
}

func (a app) main(section string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := a.store.snapshot()
		values := r.URL.Query()
		b := contextFrom(section, values)
		f := feedback{id: values.Get("place"), operation: values.Get("done")}
		if item, ok := s.find(f.id); ok {
			switch f.operation {
			case "add":
				f.message = "Added and saved " + item.Name + "."
			case "save", "undo":
				f.message = "Saved " + item.Name + "."
			case "remove":
				f.message = "Removed " + item.Name + " from Saved."
			}
		} else {
			f = feedback{}
		}
		if section == "settings" && values.Get("done") == "thumbnails" {
			f.message = "Thumbnail preference updated."
		}
		if section == "settings" && values.Get("done") == "opaque" {
			f.message = "Transparency preference updated."
		}
		if section == "settings" && values.Get("done") == "material" {
			f.message = "Translucency preference updated."
		}
		if section == "settings" && values.Get("done") == "tab-labels" {
			f.message = "Tab label preference updated."
		}
		if section == "settings" && values.Get("done") == "defaults" {
			f.message = "Default category updated."
		}
		p := mainPage(s, b, f, false)
		p.OpenForm = p.Form != nil && values.Get("add") == "1"
		render(w, http.StatusOK, p)
	}
}

func detailPage(s state, item place, b browse, offline bool) ui.Page {
	p := shell(s, b, item.ID, false)
	p.Title, p.Back = item.Name, b.url()
	p.Rows = rows(s, b, item.ID, false)
	p.Heading = "Places in " + p.Tabs[1].Label
	if b.section == "home" {
		p.Heading = "Saved places"
	}
	p.Detail = &ui.Detail{Title: item.Name, Subtitle: item.Category, Body: item.Notes}
	if !offline {
		p.Detail.EditURL = address("/places/"+url.PathEscape(item.ID)+"/edit", rvalues(b))
	}
	if s.Thumbnails {
		p.Detail.Icon = item.icon()
	}
	if offline {
		p.Notice = "Offline · Public place"
	}
	return p
}

func (a app) detail(w http.ResponseWriter, r *http.Request) {
	s := a.store.snapshot()
	item, ok := s.find(r.PathValue("id"))
	if !ok {
		p := shell(s, browse{section: "explore"}, "", false)
		p.Title, p.Notice, p.Back = "Place unavailable", "This place could not be found.", "/explore"
		render(w, http.StatusNotFound, p)
		return
	}
	b := contextFrom(r.URL.Query().Get("from"), r.URL.Query())
	if b.section == "settings" {
		b = browse{section: "explore"}
	}
	render(w, http.StatusOK, detailPage(s, item, b, false))
}

func (a app) change(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()
	b := contextFrom(values.Get("from"), values)
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		p := mainPage(a.store.snapshot(), b, feedback{message: "The request could not be read. Try again with shorter input."}, false)
		render(w, http.StatusBadRequest, p)
		return
	}
	operation, id := r.PathValue("operation"), r.PostForm.Get("value")
	var change func(*state)
	switch operation {
	case "add", "edit":
		if b.section == "settings" {
			http.NotFound(w, r)
			return
		}
		a.add(w, r, b)
		return
	case "save", "remove", "undo":
		if _, ok := a.store.snapshot().find(id); !ok {
			p := mainPage(a.store.snapshot(), b, feedback{message: "This place is no longer available."}, false)
			render(w, http.StatusNotFound, p)
			return
		}
		change = func(s *state) {
			if operation == "remove" {
				delete(s.Saved, id)
			} else {
				s.Saved[id] = true
			}
		}
	case "thumbnails":
		b = browse{section: "settings"}
		change = func(s *state) { s.Thumbnails = id == "on" }
	case "opaque":
		b = browse{section: "settings"}
		change = func(s *state) { s.Opaque, s.MoreTranslucent = id == "on", false }
	case "tab-labels":
		b = browse{section: "settings"}
		change = func(s *state) { s.HideTabLabels = id != "on" }
	case "compact":
		b = browse{section: "settings"}
		if id != "" && id != "on" {
			http.Error(w, "Choose a compact spacing setting.", http.StatusUnprocessableEntity)
			return
		}
		change = func(s *state) { s.Compact = id == "on" }
	case "accent":
		b = browse{section: "settings"}
		if !ui.ValidAccent(id) {
			http.Error(w, "Choose an accent color.", http.StatusUnprocessableEntity)
			return
		}
		change = func(s *state) { s.Accent = id }
	case "material":
		b = browse{section: "settings"}
		if id != "0" && id != "1" && id != "2" {
			render(w, http.StatusUnprocessableEntity, mainPage(a.store.snapshot(), b, feedback{message: "Choose a translucency setting."}, false))
			return
		}
		change = func(s *state) { s.Opaque, s.MoreTranslucent = id == "2", id == "0" }
	case "defaults":
		category := r.PostForm.Get("category")
		if !slices.Contains(categories, category) {
			p := defaultsPage(a.store.snapshot(), category, "Choose a category.")
			render(w, http.StatusUnprocessableEntity, p)
			return
		}
		b = browse{section: "settings"}
		change = func(s *state) { s.DefaultCategory = category }
	default:
		http.NotFound(w, r)
		return
	}
	if err := a.store.update(change); err != nil {
		log.Printf("%s: %v", operation, err)
		f := feedback{id: id, message: "The change could not be saved. Try again."}
		if operation == "undo" {
			f.operation = "undo"
		}
		p := mainPage(a.store.snapshot(), b, f, false)
		if operation == "defaults" {
			p = defaultsPage(a.store.snapshot(), r.PostForm.Get("category"), "")
			p.Forms[0].Error = f.message
		}
		render(w, http.StatusInternalServerError, p)
		return
	}
	redirect(w, r, b, operation, id)
}

func (a app) add(w http.ResponseWriter, r *http.Request, b browse) {
	editing := r.PathValue("operation") == "edit"
	id := r.PostForm.Get("id")
	if editing {
		if _, ok := a.store.snapshot().find(id); !ok {
			http.NotFound(w, r)
			return
		}
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	category := r.PostForm.Get("category")
	notes := strings.TrimSpace(r.PostForm.Get("notes"))
	problems := make(map[string]string)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		problems["name"] = "Enter a name between 1 and 80 characters."
	}
	if !slices.Contains(categories, category) {
		problems["category"] = "Choose a category."
	}
	if utf8.RuneCountInString(notes) > 800 {
		problems["notes"] = "Keep notes to 800 characters or fewer."
	}
	status, message := http.StatusUnprocessableEntity, ""
	if len(problems) == 0 {
		item := place{ID: rand.Text(), Name: name, Category: category, Notes: notes}
		if editing {
			item.ID = id
		}
		if err := a.store.update(func(s *state) {
			if editing {
				if s.Edited == nil {
					s.Edited = make(map[string]place)
				}
				s.Edited[item.ID] = item
			} else {
				s.Added = append(s.Added, item)
				s.Saved[item.ID] = true
			}
		}); err == nil {
			if editing {
				http.Redirect(w, r, b.detailURL(id), http.StatusSeeOther)
				return
			}
			redirect(w, r, b.withQuery(""), "add", item.ID)
			return
		} else {
			log.Printf("add: %v", err)
		}
		status, message = http.StatusInternalServerError, "The place could not be added. Try again."
	}
	p := mainPage(a.store.snapshot(), b, feedback{}, false)
	p.Form, p.OpenForm = addForm(b, name, category, notes, problems, message), true
	if editing {
		p = editPage(a.store.snapshot(), place{ID: id, Name: name, Category: category, Notes: notes}, b, problems, message)
	}
	render(w, status, p)
}

func redirect(w http.ResponseWriter, r *http.Request, b browse, operation, id string) {
	values := b.values()
	values.Set("done", operation)
	if operation != "thumbnails" {
		values.Set("place", id)
	}
	http.Redirect(w, r, address(b.path(), values), http.StatusSeeOther)
}

func publicPage(w http.ResponseWriter, r *http.Request) {
	s := initialState()
	switch r.PathValue("page") {
	case "home", "explore", "settings":
		render(w, http.StatusOK, mainPage(s, browse{section: r.PathValue("page")}, feedback{}, true))
	case "failed", "unavailable":
		p := shell(s, browse{section: "explore"}, "", false)
		p.Title, p.Back = "Unavailable offline", "/explore"
		p.Notice = "This page isn’t available offline. Reconnect and try again."
		if r.PathValue("page") == "failed" {
			p.Title = "Connection lost"
			p.Notice = "The change could not be confirmed. Reconnect and check before trying again."
		}
		render(w, http.StatusOK, p)
	default:
		item, ok := s.find(r.PathValue("page"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		render(w, http.StatusOK, detailPage(s, item, browse{section: "explore"}, true))
	}
}

func main() {
	config, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	data := flag.String("data", filepath.Join(config, "saved-places", "places.json"), "local data file")
	cert := flag.String("tls-cert", "", "TLS certificate file")
	key := flag.String("tls-key", "", "TLS private key file")
	flag.Parse()
	if (*cert == "") != (*key == "") {
		log.Fatal("provide both -tls-cert and -tls-key")
	}
	s, err := openStore(*data)
	if err != nil {
		log.Fatal(err)
	}
	a := app{store: s}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.main("home"))
	mux.HandleFunc("GET /explore", a.main("explore"))
	mux.HandleFunc("GET /settings", a.main("settings"))
	mux.HandleFunc("GET /settings/defaults", a.defaults)
	mux.HandleFunc("GET /settings/components", a.components)
	mux.HandleFunc("GET /places/{id}", a.detail)
	mux.HandleFunc("GET /places/{id}/edit", a.edit)
	mux.HandleFunc("POST /change/{operation}", a.change)
	mux.HandleFunc("GET /offline/{page}", publicPage)
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Assets()))
	publicFiles, err := fs.Sub(public, "public")
	if err != nil {
		log.Fatal(err)
	}
	static := http.FileServer(http.FS(publicFiles))
	for _, name := range []string{"gallery.js", "pwa.js", "sw.js", "manifest.webmanifest", "nature.jpg", "icon.svg", "icon-180.png", "icon-192.png", "icon-512.png"} {
		mux.Handle("GET /"+name, static)
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
	server := &http.Server{Addr: *addr, Handler: http.NewCrossOriginProtection().Handler(handler), ReadHeaderTimeout: 5 * time.Second}
	if *cert != "" {
		log.Printf("Saved Places: https://%s", *addr)
		err = server.ListenAndServeTLS(*cert, *key)
	} else {
		log.Printf("Saved Places: http://%s", *addr)
		err = server.ListenAndServe()
	}
	if !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
