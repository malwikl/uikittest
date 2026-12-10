# Build an app with UIKitTest

Create a directory and initialize a Go module.

```sh
go mod init example.com/myapp
go get github.com/malwikl/uikittest@v0.2.0
```

Save this as `main.go`.

```go
package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/malwikl/uikittest/ui"
)

func main() {
	content := template.Must(template.New("app-home").Parse(`{{define "app-home"}}
		<div class="ui-list-filters" role="group" aria-label="Filter places" id="filters"></div>
		<div class="ui-list-header"><button type="button" id="reset">Reset</button></div>
		<p id="place">Lakeside Park</p>
	{{end}}`))
	renderer, err := ui.NewRenderer(content)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Assets()))
	mux.Handle("GET /demo.js", http.FileServer(http.Dir(".")))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		err := renderer.Render(w, ui.Page{
			App: "My App", Title: "Places", Content: "app-home",
			Scripts: []string{"/demo.js"},
		})
		if err != nil {
			log.Print(err)
		}
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
```

Save this as `demo.js` alongside it, run `go run .`, and open `http://127.0.0.1:8080`.

```js
const filters = document.getElementById("filters");
const place = document.getElementById("place");
const reset = document.getElementById("reset");

function select(key) {
  place.hidden = key === "museums";
  for (const button of filters.querySelectorAll("button")) {
    button.setAttribute("aria-pressed", String(button.dataset.uiFilterKey === key));
  }
}

for (const [key, label, count] of [["all", "All", 1], ["museums", "Museums", 0]]) {
  UILists.addFilter(filters, {
    key, label, count, active: key === "all", onSelect: () => select(key),
  });
}
reset.onclick = () => select("all");
```

Use `UILists.addFilter` with `secondary` containing sibling controls for choices that need a separate action. Use `ui-list-header` for list-level action buttons.

Create one `new UILists.Previews(list)` per list. Call `create({id, body, extra, expanded, moreLabel, lessLabel, onToggle})` for each row and append the returned node. Call `clear()` before replacing rows and `schedule()` after insertion.

`UILists.swipeRow(row, children, actions)` wraps row content and creates one swipe action per direction. Each action supplies `side`, the visible fallback `button`, and a row-local `target` selector. The side is the edge where the action appears. Moving a row right reveals the left action. Set `fullSwipe: "immediate"` to invoke the visible control or `fullSwipe: "confirm"` to open a confirmation disclosure via the target selector. The default opens the swipe panel. The shared controller binds replacement rows automatically. The application owns the server request and how it reports errors.

See the [framework reference](framework.md) for server-rendered controls and [the Places gallery](../cmd/places/public/gallery.js) for an interactive list example.
