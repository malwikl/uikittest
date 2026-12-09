# Master/detail content

Use the opt-in layout for a browsable collection and its selected item. It does
not add search, filters, toolbar actions, a router, or application colors.

```html
<div class="ui-master-detail" data-detail-open>
  <section class="ui-master" data-ui-scroll-key="collection">
    <!-- Ordinary links to detail pages -->
  </section>
  <article class="ui-detail" data-ui-scroll-key="item-42">
    <a href="/collection" data-ui-back>Back</a>
    <!-- Application-owned detail content -->
  </article>
</div>
```

Omit `data-detail-open` and the detail pane on the collection page. Below
62.5rem the selected detail replaces the master; wider windows show both.
A standalone detail with no master stays full-width. The shell's hamburger,
tabs, search, and actions are supplied by the shared header, not by either pane.

Optional layout properties:

- `--ui-master-width`: wide-screen master width.
- `--ui-master-detail-height`: definite wide-screen height, calculated by the
  application for a standalone/custom-shell layout.

With the framework's compact header, wide master/detail layouts automatically
fill the viewport and scroll beneath the header. The framework measures its own
height, provides a scrolling top spacer and focus clearance, and softens content
behind navigation with a masked scroll edge. Applications must not hard-code a
header offset, add a second header backdrop, or clip the shared glass layer.
Narrow layouts continue to scroll as ordinary documents.

The detail pane establishes the `ui-detail` inline-size container; application
content can respond to its actual width rather than the viewport.

Give scrollable panes unique, stable `data-ui-scroll-key` values. Navigation
records visible pane offsets per history entry and restores them on Back,
Forward, and cross-document traversal without scrolling focused items into view.
Hidden panes are left alone. Fragment-based applications must announce
`ui:view-ready` after inserting replacement DOM on history traversal; routing
and data fetching remain application responsibilities.
