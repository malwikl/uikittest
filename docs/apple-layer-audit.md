# Apple layer audit — 2026-12-06

Reviewed the current official Apple HIG pages for [Materials](https://developer.apple.com/design/human-interface-guidelines/materials), [Tab bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars), [Toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [Search fields](https://developer.apple.com/design/human-interface-guidelines/search-fields), [Sheets](https://developer.apple.com/design/human-interface-guidelines/sheets), [Sliders](https://developer.apple.com/design/human-interface-guidelines/sliders), and [Toggles](https://developer.apple.com/design/human-interface-guidelines/toggles).

## What Apple actually distinguishes

Liquid Glass is a distinct functional layer for navigation and controls, above content. Standard materials establish structure within content. **Translucent does not automatically mean Liquid Glass**, and **interactive does not automatically mean a floating navigation element**.

Apple explicitly advises against Liquid Glass in the content layer, with an exception for transient interactive elements of controls such as sliders and toggles while activated. Standard content materials may themselves be translucent. Opaque surfaces in this demo are a readability choice, not a universal HIG requirement.

Regular Liquid Glass blurs and adjusts luminosity to preserve legibility; it is appropriate for most navigation and text-heavy surfaces such as menus/popovers. Clear is reserved for appropriate visually rich media contexts, with additional dimming/contrast considerations. Reducing the alpha of a CSS background does not implement native clear Liquid Glass.

## Map to this app

| Element | Semantic layer | Treatment |
| --- | --- | --- |
| Nature photo, place imagery, reading background | Content/backdrop | Real image/content, not a glass surface. Photo is a stress-test backdrop, not a requirement for shipping settings UI. |
| Place rows, settings groups, text, hints, errors, field backgrounds | Content | Standard surfaces; opaque in this demo. Scroll with the view. |
| Switch/slider row and labels | Content | Ordinary grouped row. A transient active thumb may have a local glass effect; do not float the entire row. |
| Inline segments, local filters, row actions | Content controls | Standard in-view treatment; no global elevation merely because they are controls. |
| Large view title | View/navigation context | Integrated title hierarchy, not an independently floating glass or opaque badge. On iOS, large titles can transition to the compact toolbar title while scrolling. |
| Tab bar | Floating navigation | Liquid Glass approximation above content; selected region belongs to the same bar, not another unrelated pane. |
| Back, hamburger, More, toolbar actions | Floating functional controls | Logical material-backed groupings, with actual view context; avoid giving the entire header an extra glass panel. |
| Search | Depends on placement | Toolbar search belongs to the functional layer. Inline search remains associated with the content it filters. Results and scope/filter content remain in the view. |
| Open menu/popover | Transient overlay | Above its trigger and content; regular material for text legibility. |
| Sheet | Scoped presentation above parent | May cover navigation. The form body has its own standard content surface; Cancel/Done belong to its own top toolbar on iOS/iPadOS. A sheet is not one giant glass form. |
| Confirmation/alert | Modal presentation | Above the relevant presentation with managed focus; material does not replace modality or hierarchy. |

## Web stacking contract

These are implementation choices, **not Apple-prescribed z-index values**:

1. Decorative backdrop: fixed `app-background`, z-index 0.
2. View content: `main`, z-index 1.
3. Navigation controls: `shell`, z-index 10. The entire shell is not itself painted with glass.
4. Open menus: elevated within the navigation stacking context, above the tab bar and main view.
5. Modal sheet: native HTML dialog top layer, with backdrop and inert parent interaction; not an arbitrary giant z-index.

Small thumb/selection effects use local stacking. Glass thickness, shadow and blur convey material; they are not substitutes for correct document stacking. Do not assign a transition capture to a glass ancestor: it creates a backdrop root that can isolate the effect from real page content.

### Requested compact navigation adaptation

Main views retain the full, content-sized tab bar. Secondary/detail/edit views instead render a bottom-leading parent-section pill, returning to the main section with its query/filter context. The preference to hide labels keeps the icon visible and the link name available to assistive technology. Main-to-secondary transitions can animate the bar's geometry where View Transitions are supported.

Apple generally recommends labeled, persistent tabs for discoverability. Its documented contextual tab minimization is not a blanket recommendation to replace tabs on every detail view. This compact return control and optional icons-only preference are explicit user-requested adaptations, not claims about default native tab behavior. They must preserve a reliable return to the full main navigation. The separate hierarchy Back control retains its parent-step behavior.

## Scrolling and anchoring contract

Elevation, material, and scroll attachment are three separate decisions. A glass control does not automatically need `position: fixed`; an opaque sheet toolbar can still need to remain available. Anchored navigation must not occupy the same scrolling coordinate space as ordinary rows.

The following is the intended behavior for this app, informed by Apple's platform guidance; it is not a claim that every row is already implemented.

| Element | Scroll behavior | Anchoring and interaction |
| --- | --- | --- |
| Compact-width tab bar | Remains available as the page scrolls | Anchored near the bottom safe area; content moves beneath its material. Do not scroll it away with the list. Do not add automatic hiding/minimizing merely for decoration. Apple supports contextual minimization for suitable accessory layouts, not a requirement for every app. |
| Regular-width top tab bar | Remains available while its content scrolls | Anchor within the top navigation region, following the iPad-style adaptation. Do not let a normal-flow top bar disappear just because it moved from the bottom. |
| Main/detail navigation controls: hamburger, Back, More and main-page actions | Stay available at the view edge during ordinary browsing | A compact pinned top navigation region. Detail pages still follow the agreed rule: parent Back and persistent shell, without main-page search/actions. Hide only for an intentional immersive workflow with a reliable way to restore. |
| Large view title | Moves/collapses with the beginning of the view | Transition to a compact contextual toolbar title as content scrolls beneath the navigation region. Do not pin both full-size and compact titles or turn the large title into a floating glass card. Reverse smoothly when returning to the top. |
| Toolbar search | Belongs to anchored navigation while active | Keep its field, inline clear affordance and focus coherent as content scrolls. Preserve the requested collapse-on-focus-loss behavior. Scrolling alone must not arbitrarily blur the field or discard the query. |
| Inline search | Initially scrolls with the content it searches | Position above that list. Pin to the top region only when the workflow calls for it, with a clear handoff rather than two simultaneous fields. Do not accidentally convert local search into global navigation. |
| Inline scope/segments/filter controls | Scroll with their view by default | A deliberately sticky filter header can be appropriate for a long list, but is a content-header decision. It does not become a second tab bar or inherit Liquid Glass just because it is sticky. |
| Rows, grouped settings, section footers, labels, fields, switches/sliders, validation and inline actions | Scroll together in the content layer | Keep a control attached to its label and group. Do not pin individual fields, toggle thumbs, slider thumbs, errors, or row actions to the screen. A transient control effect remains local. |
| List section headers | Scroll with the section unless a specific list style pins them | Avoid inventing sticky group headers for the inset settings list. If used in another list, pin only within that list's bounds and beneath navigation. |
| Nature photo | Currently fixed as a deliberate test wallpaper | Not an Apple requirement. Ordinary place photographs, maps and media should follow their content workflow; do not make all images fixed or add decorative parallax. |
| Open menu/popover | Stays attached to its trigger, not to an arbitrary screen point | If the anchor moves, reposition within the visible area or dismiss before the attachment becomes misleading. If a menu is too long, scroll its own bounded list. Do not leave an orphaned menu hovering after its trigger scrolls away. |
| Modal sheet | Owns its scrolling content; parent interaction/scroll is locked | Keep the sheet's Cancel/completion toolbar available. Let the form body scroll independently without moving the parent page or losing entered values. A long form should not require scrolling to the bottom merely to cancel. |
| Keyboard-visible form | Scroll the relevant view/sheet enough to reveal focus and errors | Keep the focused control and needed action above the keyboard. Respect visual viewport and safe areas; avoid stacking a tab bar, fixed submit footer and keyboard over one another. Modal sheets can cover the parent tab bar. |
| Wide list/detail layout | Prefer a single natural scroll unless independently scrolling panes serve the workflow | If panes scroll independently, each needs clear bounds and correct keyboard/focus behavior; preserve list position while reading a detail. Do not introduce nested scrolling only to mimic a screenshot. |

### Scroll-edge/material behavior

- Let moving content actually pass beneath anchored functional surfaces, so blur samples the live view rather than a frozen photograph or separate duplicate layer.
- Use a restrained scroll-edge legibility treatment when content meets top navigation. Do not paint the entire viewport with glass or add a permanent opaque toolbar strip solely to hide overlap.
- Reserve enough bottom scroll space for the last row, its actions and keyboard focus to clear the floating tab bar and safe area. Supply top scroll margins/padding for focused fields, error-summary targets and anchors beneath the pinned header.
- Keep sticky/fixed elements out of accidental clipping and containing blocks. In particular, do not animate or assign a backdrop-isolating transition capture to their shared ancestor.
- Preserve the current view's scroll position when a menu opens, a switch saves, or a slider changes material. Do not replace the view or scroll to the top for these local updates.
- Restore list position when returning from detail; preserve browser Back/Forward and per-tab context deliberately. A direct detail link must still have a meaningful parent fallback.
- Reduce Motion removes decorative travel/collapse animation, not access to navigation or the ability to scroll. Avoid scroll-jacking and gratuitous parallax.

### Current implementation gaps

- The compact-width main tab bar is fixed; secondary views use the fixed bottom-leading parent pill, and both layouts reserve bottom content clearance.
- The top shell is now sticky, keeping its toolbar and regular-width top tab bar available. The compact bottom tab bar remains viewport-anchored.
- Large titles now hand off to compact contextual toolbar titles as they cross beneath navigation. The header has a translucent backdrop and masked gradient edge; Reduced Motion removes translation. Native-device visual/motion approval remains open.
- Native browser history may restore document scroll, but explicit per-tab/list-detail scroll preservation is not yet a verified feature.
- Menus currently have bounded internal scrolling but do not yet implement a complete reposition/dismiss policy for a moving anchor.
- Dialogs lock parent scrolling, but a pinned sheet toolbar and physical-keyboard/visual-viewport verification remain open.

### Acceptance checks

1. Scroll a long browse/settings view slowly and quickly in portrait, landscape and regular widths; navigation remains reachable and the final control clears it.
2. Observe title collapse/expansion and material contrast over bright, dark and detailed photo/list regions; check that anchored controls do not jump during transitions.
3. Open search and menus at several scroll offsets. Query/focus persist appropriately, menus remain attached or dismiss, and local saves do not reset position.
4. Open a detail, return, switch tabs and use browser Back/Forward. Verify the intended section, selection, query and scroll restoration.
5. Test long forms, validation links and a sheet with the iPhone keyboard showing. Focus, errors, Cancel and completion actions must remain usable.
6. Repeat with large text/zoom, reduced motion/transparency, and VoiceOver. Verify sticky elements do not obscure focus or create confusing reading order.

## Audit findings

Correct in the current implementation:

- Navigation floats above content; grouped rows and forms are not glass cards.
- Photo is app-owned content; no remote image is needed at runtime.
- The same view remains visible beneath navigation; blur samples actual underlying content.
- More/Balanced/Reduced affect navigation material, not global text opacity. System accessibility overrides remain authoritative.
- Text-heavy menus now retain regular material even when the tab bar is more translucent.
- The modal dialog uses the native top layer and separates its form surface from navigation.

Remaining design-conformance work, **not silently marked as complete**:

- Photo-test large-title backgrounds still look like separate rounded badges. The title now fades into pinned navigation while scrolling, but its at-rest content treatment still needs native-reference visual review.
- The repeated app-name label beside the hamburger has been removed and the toolbar now shows a compact contextual title after scrolling.
- Sheet Cancel/Submit currently live at the form footer; iOS/iPadOS guidance places Cancel at the leading top-toolbar edge and completion at the trailing edge.
- Toolbar search needs a deliberate unified navigation presentation and motion, distinct from an inline search field. Preserve Return, inline clear, and focus-loss behavior.
- The gallery's standalone switch is not an iOS settings-row example. For iOS alignment, demonstrate switches within list rows; distinguish desktop checkbox/radio conventions from iOS selection-list styling.
- A three-stop material preference is an application control, not an Apple system appearance API. Its wording and text contrast require visual approval.
- Native luminosity adaptation, refraction, active control effects and exact motion are not provided by CSS alpha plus blur. Physical-device and official-sample comparison remains open.

Do not redesign the app shell or replace the agreed main/detail navigation rules without a separate implementation decision. This audit records the correction direction; it does not claim that every remaining visual discrepancy has already been implemented.
