# CookIndex backport plan

Status: proposal, not an implementation specification or a claim of Apple endorsement. Adapt to the existing framework and validate against current Apple Human Interface Guidelines.

Implemented locally: bidirectional/icon swipeouts, opt-in full-swipe confirmation,
native modal confirmation, pull-to-refresh, corner-anchored glass overlays,
animated reordering with exclusive action mode, inset field outlines, and a
measured single-row adaptive search/action toolbar. Shared navigation tracks
history entries and opens external HTTP(S) links in safe new tabs.
See `framework.md` for the contracts. Source assets are maintained in `ui/assets/`
and mirrored in CookIndex. Browser/device acceptance below is still required.

## Goal and boundaries

Bring proven, reusable improvements from CookIndex into `ui/` without bringing over its routes, recipes, storage, offline policy, or product-specific labels. Preserve existing Places behavior and progressive enhancement. Extend and test one control at a time.

The search-clear visibility fix has already been applied locally to `ui/assets/app.js`; review and retain it with a regression test.

## Priority 1: adaptive header and search

### Interaction contract

* Search opens and expands **inside the existing header**, never as a second row beneath it. Focus the input when opened; retain the query until explicitly cleared. Escape closes search and returns focus to its trigger without silently discarding the query.
* As search gains space, first compress the contextual title, then visually hide it if necessary. Keep the page heading and accessible name available to assistive technology; do not remove the document's semantic title.
* Keep search usable at narrow widths and large text sizes. Move lower-priority actions into a trailing **More** (`…`) menu as needed. The overflow button exists only while actions are actually overflowed; if everything fits, show the actions directly. Keep each action reachable by keyboard, touch and assistive technology and preserve menu order and action semantics.
* Give actions explicit priority and stable identity. The app supplies labels, icons, priority and whether an action may overflow. Never move a focused control without restoring equivalent focus. Avoid reordering the DOM solely for visual layout.
* Consider a shared, visually unified glass capsule for adjacent actions to reduce redundant padding and backgrounds. Controls remain separate hit targets (at least 44 × 44 CSS pixels), with distinct accessible names, visible focus, and appropriate contrast. Provide opaque/reduced-transparency and reduced-motion fallbacks; do not depend on blur for legibility.
* Avoid oscillation as the available width changes: measure actual available space, include the overflow control's width, and use a stable fit calculation with hysteresis or equivalent. Recalculate for resize, font loading, localization, dynamic labels, text scaling and toolbar state. No clipped or overlapping controls.

### Target behavior

```text
Wide:          [≡]  All recipes                  [⌕]  [ +  |  ◷ ]
Search open:   [≡]  All…          [⌕ Search recipes____ ×] [ + | ◷ ]
Narrow:        [≡]                [⌕ Search recipes_ ×] [ … ]
Overflow:                                               ┌──────────────┐
                                                        │ +  Add       │
                                                        │ ◷  Timer     │
                                                        └──────────────┘
```

Illustrative only: actual fit is measured, not determined by fixed breakpoints. The app can mark a running timer as high priority or provide a compact running indicator; an overflowed timer must still communicate its running state accessibly. If the menu is open while layout changes, preserve a predictable focus target and close or update it safely.

### Work

1. Define a generic toolbar-action model, including action priority, grouped presentation, overflow representation, accessible label and optional status. Support links, buttons and menus without duplicating form behavior.
2. Prototype inline search expansion and title compression; ensure search input is never moved below the header. Preserve non-JavaScript search as a functional navigation.
3. Implement measured overflow and keyboard-accessible More menu. Test with and without search, with no overflowable actions, and while content or font size changes. Do not copy CookIndex's temporary overflow guard as the framework contract.
4. Add reusable grouped controls and material fallbacks; test target sizes and contrast.
5. Add component tests plus browser checks at 320px and narrower where feasible, landscape, large text, German/long labels, zoom, keyboard, screen reader and reduced transparency/motion. Verify focus, timer/status visibility, no horizontal overflow and search submission.

## Priority 2: reusable controls

Evaluate and port independently, with focused tests and examples:

* Toolbar links, labeled/icon-only buttons, accessible labels, download and full-navigation attributes where generally useful.
* Grouped navigation destinations and a labeled selection control, without assuming CookIndex collections.
* Settings preference grouping and opt-in change-to-submit, with a no-JavaScript submit fallback and clear error feedback. Do not assume persistence mechanism.
* Reusable list rows and context actions, including accessible alternatives to swipe. Validate gestures separately before making them framework defaults.
* Search-clear regression test covering both fragment-update and normal form submission modes.

Keep recipe cards, cooking timers, import flows, offline rendering and application-specific strings in CookIndex unless independently designed as generic components.

## Integration and acceptance

Build and test `uikittest`, exercise Places for regressions, then integrate the reviewed components into CookIndex and rerun its tests and browser workflows. Document API and migration examples. Test on real iPhone Safari when available; simulated browser widths alone are not physical-device verification. Record the exact source revisions and changes ported so the two copies do not silently diverge.
