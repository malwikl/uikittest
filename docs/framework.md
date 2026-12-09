# Framework and demo boundary

`ui/` supplies presentation, not an application. `cmd/places/` is the demo
consumer. Home, Explore, Settings, catalog data, gallery behavior, preference
storage, the photograph and offline policy belong to the demo.

## Application composition

Construct a `ui.Renderer` once using `ui.NewRenderer(applicationTemplates)`.
Render `ui.Page{Content: "your-template", Data: yourData, ...}`. Application
templates receive the Page and can call framework templates such as `field`,
`form`, `link`, `icon`, `command`, and `settings` (the grouped-row primitive).
Framework template names are reserved. User values remain automatically escaped
by `html/template`; raw HTML conversion is not required.

`Renderer.RenderTemplate` renders individual controls or application fragments
without requiring a shell. `Form.Field` produces scoped field IDs. Applications
may own their form markup or use `Form.Method` and `Form.Encoding`.

The new renderer defaults to empty content. `ui.Render` and Page's fixed content
fields remain a compatibility API; new applications should use composition.
The demo's composition lives in `cmd/places/templates/content.html`.

## Navigation

Applications supply tabs, destinations, actions, Back, Section and Depth.
JavaScript does not inspect application path names. Missing transition context
uses a neutral fade. Native links and browser history remain authoritative.

`Page.DestinationGroups` optionally replaces the flat `Page.Destinations` list:

```go
DestinationGroups: []ui.NavigationGroup{
    {Title: "Library", Links: []ui.Link{
        {Label: "All", URL: "/library", Active: true, Current: true},
        {Label: "Recent", URL: "/library/recent"},
    }},
    {Title: "Categories", Links: categoryLinks},
},
```

The destination panel has one shared material surface. Groups and lists are
transparent; secondary section headings align with the row labels. Only the
selected destination uses an accent-tinted fill and accent text. Rows retain
44px minimum touch targets, wrapping labels, keyboard focus, and native links.
`Current` sets `aria-current="page"` and also highlights the row; `Active` can
highlight a parent destination without claiming it is the current page.
Empty groups are omitted. Applications own labels and selection; no recipe
or category policy is embedded in the framework. For custom popovers, put
`class="ui-navigation" data-ui-popover-panel` on the panel and render the
`navigation-groups` template with a `[]ui.NavigationGroup`.

This extraction preserves the existing detail presentation (Back instead of
hamburger, parent-section pill). It does not silently resolve the conflicting
AGENTS.md requirement to retain hamburger and all tabs. That policy change
remains separate from the appearance-preserving extraction.

## Progressive enhancement

### Swipeout rows

Include `ui-swipeout` and `data-swipeout` on a row. Inside it, use a
`ui-swipeout-container` containing `ui-swipeout-actions` (with
`data-swipeout-actions`, `aria-hidden="true"` and `inert`) and
`ui-swipeout-content`. Action buttons use `data-swipeout-target` with a
selector scoped to the row. The target can be a `details` element; its
ancestors open and its summary receives focus. Mark the visible alternative
action control with `data-swipeout-fallback`. Supply a usable native actions
menu and confirmation without JavaScript.

An action can opt into a full left swipe with `data-swipeout-overswipe`. It
invokes the same action as tapping the revealed button. For destructive
operations, target a confirmation, not a deletion form or submit button.
Swiping does not itself submit forms. Applications supply labels and own
confirmation and persistence. Customize `--swipeout-width` for action labels.
Only one row is revealed at a time; Escape and outside taps close it. Mouse
and touch use the same pointer-following interaction. The inset pill buttons,
10px gaps, rounded active row, and expanding destructive action are inspired by
[Framework7's iOS swipeout](https://framework7.io/docs/swipeout); there is no
Framework7 dependency. The red is darkened for white-label contrast.

### Modal confirmations

#### Responsive presentations and badges

`Page.Dialogs` renders reusable `ui.Dialog` disclosures. Set a unique `ID`,
`Trigger`, `Title`, optional `Message`, and `Actions`. `Kind` defaults to an
alert; `"actions"` presents choices, and `"sheet"` with `Form` presents a short
editor. Application templates can also call `{{template "dialog" .}}`.
Actions with a URL are ordinary POST forms with application-owned hidden fields.
Actions without a URL close with `Value`; listen for the bubbling
`ui:dialog-result` event (`detail.value`). Destructive actions use
`Role: "destructive"`; cancellation uses `Role: "cancel"`. Never use a preview
result handler as authorization for a real destructive operation.

Alerts remain centered and reject backdrop/swipe dismissal. Action sheets use
compact, separated rows and a distinct Cancel action; they appear at the bottom
on compact screens and near the trigger on wide screens when it remains visible.
Otherwise they center. Task sheets open large on compact screens and as bounded
centered forms on wide screens. Short viewports use the available height.
Cancel stays top-leading and Save top-trailing, separate from one another.
Very narrow layouts put the title on its own row without hiding either action.
Form content scrolls independently; viewport changes do not replace the form.
The task content is opaque; only appropriate controls use the glass approximation.

Use `UI.openDialog(id)` and async `UI.closeDialog(id, result)` for app-driven
presentation. The latter is a dismissal request, not a bypass for unsaved edits.
Cancel, Escape, backdrop and downward touch gestures from the compact sheet header
share the discard guard. Touch gestures never start in a field or on a button.
During an application write, mark the form `data-pending` or `aria-busy="true"`
to reject dismissal. Clear that state after success/failure. On successful
asynchronous save call `UI.markFormSaved(form)` before requesting closure.
Failures must retain entered values and show inline feedback. Ordinary POSTs
remain server-authoritative; no fetch/save protocol is imposed by the framework.
Only one task/alert is opened at a time; the discard confirmation is the narrowly
scoped exception. Browser exit warnings remain best-effort.

Custom application sheet markup can use `dialog.ui-sheet[data-ui-sheet]`.
Existing `Page.Form`, `OpensForm` links, `#sheet`, and `.sheet-fallback` routes
share this controller. Without native dialog support the disclosures and real
form routes remain functional. Discard labels default to English; applications
can provide localized `data-ui-discard-title`, `data-ui-discard-action`,
`data-ui-cancel` and `data-ui-close` on the document element.

For badges, assign a stable `Link.ID` and optional
`Badge: &ui.Badge{Count: 123, Label: "123 unread messages"}` to a tab. Zero/negative
counts hide the badge; values above 99 display `99+` without truncating the
accessible count. `Attention: true` displays `!`. Supply localized `Label` text.
`UI.setTabBadge("messages", {count: 12, label: "12 unread messages"})` updates
presentation only; pass `null` to clear it or `{attention: true, label: "..."}`
for attention. The app owns unread state and transport, including push updates.
Badges remain visible with hidden labels and don't announce background changes
through a live region.

The demo gallery at `/settings/components` exercises all presentations and
badge values. It never saves or deletes cookbook/message data. Verify narrow,
wide and short viewports, keyboard focus/Escape, dirty dismissal, successful and
failed writes, reduced motion/transparency and physical iPhone keyboards.

The reusable `dialog.js` enhancement upgrades `details[data-ui-dialog]` into a
native modal. Put the confirmation body in a child with `data-ui-dialog-content`
and class `ui-confirmation`, and supply `aria-labelledby` and `aria-describedby`
pointing to the title and explanation. The disclosure summary is the keyboard
trigger and remains functional without JavaScript or native dialog support.
Buttons marked `data-ui-dialog-close` cancel; put `autofocus` on Cancel.
Applications own the form URL, hidden fields, labels, and destructive submission.
The framework never submits the confirmation for a swipe.

```html
<details data-action="delete" data-ui-dialog>
  <summary>Delete item</summary>
  <div data-ui-dialog-content class="ui-confirmation"
       aria-labelledby="delete-title" aria-describedby="delete-description">
    <h2 id="delete-title">Delete this item?</h2>
    <p id="delete-description">Explain what will be removed.</p>
    <form method="post" action="/items/delete" class="ui-confirmation-actions">
      <button type="button" data-ui-dialog-close autofocus>Cancel</button>
      <button class="ui-confirmation-destructive">Delete</button>
    </form>
  </div>
</details>
```

In repeated rows, give every title and description a unique ID. A swipeout
button with `data-swipeout-target="[data-action='delete']"` opens this modal;
add `data-swipeout-overswipe` to opt into full-swipe confirmation too.
Native modality traps focus, makes the background inert, and supports Escape.
Closing returns focus to the keyboard trigger or the row's fallback link.

### Glass overlays and corner anchoring

Framework toolbar popups are enhanced automatically. For a custom control,
use `details[data-ui-popover]` with a direct `summary` trigger and a direct
child marked `data-ui-popover-panel`. This supports navigation lists as well
as custom forms without app-specific selectors:

```html
<details data-ui-popover>
  <summary>Actions</summary>
  <div data-ui-popover-panel>
    <a href="/export">Export</a>
    <button type="button">Another action</button>
  </div>
</details>
```

The panel overlays the trigger. Its nearest viewport corner determines the
anchor: top-right controls align their top/right edges, top-left controls
align top/left, and lower controls align their bottom edge instead. Position
is clamped to the visual viewport with an 8px inset and recalculated for
scrolling, resizing, panel size changes, font loading, and virtual keyboards.
The Popover API puts supported panels in the top layer without moving their
DOM or breaking form handlers; older browsers keep a positioned disclosure.
The panel takes keyboard focus, Escape restores the trigger, and an outside
pointer closes it. Native links and form semantics remain unchanged.

`overlay.css` gives open dialogs and panels the same translucent material,
blur, highlight and shadow. This is a CSS glass approximation, not Apple's
native Liquid Glass renderer. Opaque preferences, reduced transparency,
increased contrast and unsupported blur use solid surfaces. Reduced motion
disables the opening scale animation. Reading surfaces are still opaque.

### Pull to refresh

Set `Page.Refresh = &ui.Refresh{}` to opt into document pull-to-refresh, or
provide translated `Label`, `Pull`, `Release`, `Busy`, and `Error` strings.
Places enables it on its main lists; CookIndex enables it on the cookbook list.
The component activates only for a downward single-touch drag at scroll top;
horizontal swipes, upward scrolling, form fields, and open dialogs are excluded.
Use `data-refresh-ignore` for other interactive regions. A short pull cancels;
a longer pull followed by release refreshes. Reduced motion removes translation
and spinner animation. A keyboard-focusable Refresh button is also provided.
Nested scrolling containers are not supported.

The default action reloads the current page. For an async application update,
synchronously supply a promise in the bubbling `ui:refresh` event:

```js
document.addEventListener("ui:refresh", event => {
  event.detail.respondWith(reloadApplicationData()); // returns a Promise
});
```

Resolution clears the indicator; rejection announces an error and allows retry.
Only one refresh runs at a time. `preventDefault()` without `respondWith`
cancels the reload. Apps retain ownership of fetching, caching, and offline policy.

These controls are authored in `uikittest/ui`; their assets and refresh template
are mirrored unchanged in CookIndex's `internal/ui`. App-specific cookbook
templates, database operations, translations and service-worker caches are not
framework code. Both repositories currently have uncommitted source, so no
stable source revision is available yet.

Search is native by default. `Search.Targets` opts into fragment updates using
semicolon-separated application selectors; `CountSelector` optionally emits
`ui:search-results` with `{count, status}`. The application supplies announcements.

Preference preview emits `ui:preference-preview` with `{value}`. Appearance
values and storage are application policy. `window.UI.setAppearance` and
`setTabLabels` expose visual effects without persistence.

`Page.Compact` enables tighter spacing without reducing 44px touch targets.
`Page.Accent` selects `blue`, `green`, `purple`, `orange`, or `pink`; each palette
has light/dark colors. The default empty accent preserves the original theme.
`window.UI.setCompact(bool)` and `setAccent(name)` update presentation without
storage. Applications can override `--accent-light` / `--accent-dark` on
`body[data-accent]` for custom brand colors (verify contrast on both themes).
`SettingsRow.Select` provides a native preference selector, using the same
preview/save events and rollback behavior as switches and sliders.
The Places demo persists density and accent in its existing settings store.

Preference saving emits `ui:preference-save` with `{data, control, respondWith}`.
An application synchronously calls `respondWith(promise)`; resolution confirms
the save, rejection restores the previous control value. Without a handler the
form submits normally. Redirect/HTML confirmation is a Places demo protocol,
implemented in its public/pwa.js, not framework policy.

Gallery validation and no-submit behavior also live in that demo script.

## Appearance and verification

This extraction deliberately leaves ui/assets/app.css and icons.svg unchanged:
tokens, materials, dimensions, typography, responsive rules and motion timing
are preserved. Template classes and nesting are retained by the demo.

Run `go build ./...` and `go test -race ./...`. Rendering tests are not visual
approval. Screenshot comparison, physical Safari, VoiceOver and motion sign-off
remain separate acceptance checks; unchanged CSS alone cannot certify them.
