# Title bar behavior

The reusable shell hands off the expanded page title to a leading-aligned compact
title as the expanded title scrolls underneath navigation. Controls do not move
during the handoff. Pages opting into `CompactTitle` retain their centered,
compact-only presentation and one semantic heading.

## Page metadata

`ui.Page.Title` is the primary page name. Optional `TitleSubtitle` supplies
secondary context in both presentations. It is escaped like other page text;
leave it empty to omit the secondary line. Do not concatenate secondary context
into the primary title just to display it in the toolbar.

The compact duplicate is hidden from assistive technology. The original `h1`
remains available to heading navigation even after scrolling.

## Layout and scrolling

- Leading navigation, title, and trailing actions have separate layout groups.
- At narrow widths priority actions remain in More. At regular widths they
  also yield to the title when their measured labels leave insufficient space.
- Open search occupies a separate full-width row.
- Handoff geometry follows the visible toolbar/search edge, including in-flow
  desktop tabs but excluding bottom-fixed mobile tabs and shell padding.
- Only title opacity and translation change. Material opacity follows scrolling;
  blur and layout height are not animated. Reduced motion removes translation
  and uses a discrete title handoff.
- Resize, font loading, search toggles, and restored-page events recalculate
  geometry. Opaque and system accessibility material overrides remain in place.

## Verification

Run `go build ./...` and `go test -race ./...`.

Browser checks covered 320, 390, and 844 CSS-pixel viewports: expanded/collapsed
states, scrolling back to the top, anchored controls, optional subtitles,
search expansion, enlarged text, and priority-action overflow/restoration.
These checks do not replace physical iPhone Safari/Home Screen testing,
VoiceOver, or light/dark and system accessibility visual sign-off.
