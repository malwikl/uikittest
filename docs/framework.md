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

Back controls use `data-ui-back` (or `Link.Back`). A bounded session stack
tracks actual history-entry identities, URLs, query strings, focus IDs and
document scroll positions. `pushState` creates an entry; `replaceState` keeps
its identity. Browser Back/Forward, reloads and bfcache traversal retain the
stack. Direct links without an in-app predecessor use the supplied fallback
URL rather than navigating out of the app. Fragment consumers should update
history before replacing their outgoing DOM, then dispatch `ui:view-ready`
after a history traversal's replacement DOM is ready. Embedded previews do
not write to their parent tab's stack.

All external HTTP(S) links open in a new tab with `noopener noreferrer`,
including dynamically inserted or updated links. Same-origin navigation,
`mailto:` and `tel:` stay native. Applications should still render explicit
safe target/rel attributes on external links if non-JavaScript support is needed.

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
Use `data-swipeout-side="left"` for actions revealed by dragging right;
the default is the right side, revealed by dragging left. Both sides can
coexist on one row. Each panel starts `aria-hidden="true" inert`; the controller
exposes only the revealed panel. ArrowLeft/ArrowRight on the fallback link
also reveal actions; Escape closes them.

For icon-only actions use `ui-swipeout-icon-action`, an SVG rendered by `icon`,
and explicit `aria-label` and `title`. Text buttons and native links work too:

```html
<div class="ui-swipeout-actions" data-swipeout-actions
     data-swipeout-side="left" aria-hidden="true" inert>
  <button type="button" class="ui-swipeout-icon-action"
          data-swipeout-target="[data-action='edit']"
          aria-label="Edit item" title="Edit item">
    <svg class="icon" aria-hidden="true"><use href="/ui/icons.svg#edit"></use></svg>
  </button>
</div>
```

Only one row is revealed at a time; Escape and outside taps close it. Mouse
and touch use the same pointer-following interaction. The inset pill buttons,
10px gaps, rounded active row, and expanding destructive action are inspired by
[Framework7's iOS swipeout](https://framework7.io/docs/swipeout); there is no
Framework7 dependency. The red is darkened for white-label contrast.

### Lists, long press, density and reordering

Use `ui-list` on a list and stable `data-row-id` values on its direct rows.
`ui-row-navigation` adds a trailing navigation chevron (mirrored in RTL).
Separators use `--cell-inset` on both sides. `Page.Compact`, `UI.setCompact`
or a list's `data-density="dense"` reduce rows to 44px without shrinking
interactive targets. Compact preference storage belongs to the application;
CookIndex exposes it in Settings, not as an inline cookbook-list toggle.

Long-press (500ms), right-click or ContextMenu/Shift+F10 can open a row's
`details[data-row-actions-menu][data-ui-popover]` alternative actions.
Give its summary `ui-row-action-trigger` to reveal it on keyboard focus
without requiring a permanent ellipsis. Movement cancels long press so it
doesn't compete with scrolling or swiping.

Opt into sorting with `data-reorderable`. Put a native button marked
`data-reorder-handle hidden` on the **left** of the row and a
`data-reorder-start` button in its actions menu. A `data-reorder-done="list-id"`
button belongs in the application's action bar: it is hidden outside sorting
mode. `data-longpress="reorder"` starts sorting and picks up the pressed row
directly instead of opening the actions menu (CookIndex uses this).

Dragging shows the actual picked-up row, a placeholder, animated neighboring
rows and an animated drop. Keyboard handles support ArrowUp/ArrowDown/Home/End.
Pointer cancellation/Escape cancels a drag. Reduced motion disables displacement
animations but retains the placeholder and picked-up styling.

Sorting is an exclusive action mode: the shared toolbar hides all controls
except its Done button, and rows hide their swipe/context actions and disable
navigation. `ui:reorder-mode` announces mode changes. Leaving sorting restores
the normal controls without resetting their application state.

Persist with a synchronous response to the bubbling `ui:reorder` event:

```js
document.addEventListener("ui:reorder", event => {
  event.detail.respondWith(saveOrder(event.detail.ids)); // Promise
});
```

`previousIds` is available too. While pending, further reordering is blocked.
Failure restores the previous DOM order and announces `data-reorder-error`
through the element whose ID is `data-reorder-status`; success announces
`data-reorder-saved`. With no handler, order changes are in-memory only.
CookIndex supplies a transactional backend and optional position migration.

### Adaptive toolbar and inline search

`toolbar.html` is the single framework-owned header component, used by both
the framework shell and CookIndex's compatibility shell. Applications supply
`ToolbarLinks`, `ToolbarMenus`, `LeadingMenus`, `Actions` or a custom `Toolbar`
template for contents only; they do not supply coordinates or header widths.
`NewRendererWithFuncs` supports application template helpers for custom contents.
`Page.Narrow` affects reading content, not the independent `--header-width` rail.
The desktop/iPad masked gradient remains visible even at scroll position zero.
Both shells also delegate tabs to `header-tabs` in that component. Tabs remain
global navigation, never an action group, and remain available on detail pages.
The framework measures their full labeled width and combines them with the
toolbar on one centered row only when both control wings (including space for
anchored search) fit. Otherwise it retains a separate top row on regular windows
and bottom tabs on compact windows. It never truncates tabs or moves them into
action overflow. Current-view titles use the available leading space.
The inline capsule clears the mobile bottom inset and determines the toolbar's
minimum row height from its natural height, including padding. This keeps the
selection inside the capsule at larger text sizes and with icon-only labels.
Destination controls are rendered only when an application supplies destination
links, groups, or a selection; an empty model leaves Back intact without an empty
menu button.

Compact-header master/detail panes extend behind the chrome automatically; the
framework owns the viewport height and top spacer. This gives the soft edge real
scrolling content to blur, rather than a flat tinted band above separate panes.

This follows Apple's distinction between [tabs for top-level navigation](https://developer.apple.com/design/human-interface-guidelines/tab-bars)
and [toolbars for view actions](https://developer.apple.com/design/human-interface-guidelines/toolbars),
including its recommendation to combine them horizontally in iPadOS when useful.
The masked material approximates a web scroll-edge treatment, not native Liquid
Glass. Opaque/reduced-transparency/high-contrast fallbacks remain in force.

`data-ui-toolbar` enhances this shared component. Search captures the closed
button's rectangle and expands inward from the original edge, like a corner-
anchored action panel. Collapsing trailing actions must not move that edge.
The title truncates, then visually hides
while the semantic page heading remains available. A measured temporary
overflow moves actual controls, retaining native forms and their listeners.

`Link.Key`, `OverflowPriority` (higher stays visible longer), `Priority` (100)
and `NeverOverflow` configure links. Custom controls can use
`data-toolbar-key`, `data-toolbar-priority` and `data-toolbar-never-overflow`.
Leading contextual controls opt in with `data-toolbar-overflowable`; primary
navigation controls stay in place while search is closed. During anchored
expansion, controls overlapping the search field can temporarily overflow too,
remaining accessible in More. Overflow preserves original action order.
`data-toolbar-status` keeps a running-state label visible on More when the
corresponding control is overflowed. CookIndex uses this for its timer.

Resize/font loading recalculates fit without moving the search input.
An already-open overflowed submenu is not reparented on every status update.
Focus transfers to a predictable trigger if its control must move into a
closed overflow. Escape closes search and returns focus without clearing
the query. The shared fields stylesheet keeps all focus/error outlines inset
on the control itself; `ui-field-stack` and `ui-field-grid` provide label gaps.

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
are shipped as part of the versioned Go module used by CookIndex. App-specific cookbook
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
`Page.Accent` selects a theme-aware palette. The built-in palettes are `blue`,
`green`, `purple`, `orange`, and `pink`. The default is blue.
`window.UI.setCompact(bool)` and `setAccent(name)` update presentation without
storage. To use a custom brand palette, set `Page.Accent` to an application
palette name and define `--accent-light` and `--accent-dark` on the matching
`body[data-accent]` selector. Framework controls use `--accent` for their
interactive states. Application components can use the same token alongside
`--on-accent` for text on accent fills, `--accent-tint` for subtle backgrounds,
and `--accent-hover` for filled hover states.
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
