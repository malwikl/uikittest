# Shared interaction checks

The reusable implementations live in `ui/assets/{swipeout,dialog,refresh,overlay}.{js,css}`.
CookIndex uses matching copies in `internal/ui/assets`; the refresh-control
template is shared too. These are currently uncommitted local sources rather
than a versioned framework release.

## Verified in desktop Chromium, 2026-12-09

* Actual mouse input: dragging a cookbook row reveals actions without navigating;
  full dragging opens the same native modal as tapping Delete.
* Modal: Cancel receives focus; Tab cycles within the modal; Escape cancels and
  returns focus to the row link. No deletion was submitted during these checks.
* Glass: the modal and timer/navigation panels use the translucent surface and
  `blur(28px) saturate(180%)`.
* Corner positioning: top-left, top-right, bottom-left and bottom-right placements
  align with their triggers within subpixel rounding and stay inside the viewport.
* A same-origin 320px-wide frame: timer anchors top-right and recipe navigation
  anchors top-left, both in the top layer and without document horizontal overflow.
* Synthetic touch-event checks, not physical touch: short pulls and horizontal
  gestures do not refresh; a threshold-crossing pull calls the async handler
  once; duplicate activation while pending is ignored; success resets busy state;
  failure announces the supplied error and permits retry.
* Go rendering tests cover refresh opt-in, defaults, translated/escaped labels,
  served assets, and absence of application routes in generic interaction scripts.

## Still required

Physical iPhone Safari / VoiceOver, actual touch scrolling and OS overscroll,
large text, reduced-transparency/motion settings, and unsupported-browser checks.
The narrow frame is not a physical-device validation. CSS blur approximates glass;
it is not Apple's native Liquid Glass material.

## Follow-up checks

* Actual mouse dragging of reorder handles changes DOM order, emits `ui:reorder`,
  animates neighboring rows with 200ms FLIP transitions, and leaves no placeholder.
  The browser fixture intercepted persistence, so these checks did not change
  the application's saved order.
* Synthetic held-pointer check: CookIndex's long press enters sorting directly,
  picks up the row, shows Done in the toolbar and does not open the actions menu.
* Done is hidden outside sorting. Handles precede navigation content on the left.
* Dense rows measure 44px; separator insets measure 16px on both sides.
* Seven pure JavaScript policy tests cover direct-link fallback, Back with query/
  scroll/app-state restoration, replaceState identity, duplicate URL branches,
  cross-document traversal, external-link targets and non-object state payloads.

Run `deno test --allow-read ui/navigation_test.js` in addition to the Go suite.
The history mocks complement, but do not replace, browser traversal checks.
