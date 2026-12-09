# Settings-inspired UI and layout improvement plan

Status: direction approved by the user; shared layout, row and form adjustments implemented. Final physical-device and visual approval remain pending.

## Reference analysis

Primary references: the three supplied Apple Settings screenshots (root Settings, Bluetooth detail, and cellular-plan label selection). These demonstrate three different page types, not one universal card layout.

| Pattern | What the reference does | Lesson for this app |
| --- | --- | --- |
| Background | Quiet, near-neutral grouped background; opaque white content groups | Let grouping and typography carry hierarchy, not photographic contrast or shadows. |
| Root page | Large leading title, contextual explanation, then distinct groups | Give Settings a clear entry point without repeating its title in competing locations. |
| Detail navigation | Circular Back control; the label-selection page has a centered compact title | Support explicit title presentation rather than giving every detail a large heading that must collapse. |
| Introductory detail | Bluetooth puts its icon, title, explanation, divider and primary switch in one group | Use an introduction only for a setting that genuinely needs explanation; do not make every setting a hero card. |
| Group shape | Broad continuous-looking corners, no visible card border or content shadow | If rounded groups are approved, round the group, not each row. |
| Row anatomy | Leading label, trailing value, then one appropriate accessory | Use shared alignment tracks for values, switches, disclosure arrows and selection marks. |
| Separators | Fine inset rules; icon-bearing rows align rules with the text column | Separator position belongs to row anatomy, not one hard-coded inset everywhere. |
| Typography | Strong title, regular row labels, muted section headings/status/help | Separate size, weight and color roles instead of making everything semibold. |
| Selection | A trailing blue check identifies the selected label | Single-choice settings can look like selectable list rows while retaining radio semantics. |
| Controls | Green enabled switches; blue links, information actions and selection | Distinguish an enabled preference from navigation/selection accent. |
| Search | Root Settings has a floating bottom search surface | This is screen-specific, not evidence that every page needs bottom search. |

### Provisional geometry

The supplied images appear scaled. Treat these as starting CSS values, not measured UIKit specifications:

- Outer group inset: approximately 16px; row content inset: approximately 20px.
- Ordinary one-line rows: approximately 52px tall; maintain at least a 44px interactive target.
- Group corner radius, if approved: approximately 24–28px, rather than the current 12px.
- Large title: approximately 34px bold; row label: 17px regular; compact navigation title: 17px semibold.
- Section heading: approximately 17px semibold and muted; help: approximately 13px regular.
- Group spacing: approximately 24–32px, adjusted for headings and footers.

Use relative text sizing, flexible row heights and shared tokens. Do not copy screenshot pixels, status-bar spacing, or truncation behavior blindly.

## Current implementation findings

Based on current source; saved visual candidates are historical and do not fully represent today's layout.

1. `ui/assets/app.css` already provides neutral light/dark colors, opaque grouped surfaces, Retina hairlines, safe-area handling and 44px targets. Preserve these foundations.
2. The demo supplies a photograph, and CSS creates separate background patches behind the title and settings sections. This fragments the quiet Settings composition.
3. Settings groups have a 42rem maximum width but the shell/title allow 70rem. On wide screens their leading alignment and overall composition need a deliberate shared content rail.
4. `.settings-row` has no explicit 17px text size. Values can wrap anywhere and compete with labels without a defined width policy.
5. All settings separators use the same inset even when a row contains an icon. Icons are bare symbols rather than consistent category tiles.
6. `.settings-group > h2` is dark semibold, while grouped-form legends are small uppercase regular text. Neither consistently matches the supplied muted, sentence-case heading treatment.
7. Switches use `--accent` for their enabled track; Apple’s examples distinguish green switch state from blue interaction accent.
8. Every page renders a large `h1`, and the compact toolbar title only emerges during scrolling. Short settings subpages need a compact-title option, with one accessible page heading.
9. Settings helper text mixes saving behavior, slider instructions, accessibility precedence and no-JavaScript instructions into one long footer.
10. The defaults page is an explicit Save/Cancel form with native radio controls. This is valid behavior; Apple's checkmark appearance must not accidentally imply immediate saving.
11. There is a documentation conflict: `docs/design-system.md` requires flat settings groups, but current CSS still rounds them. Resolve the intended direction before changing group geometry.

## Implementation sequence

### 1. Agree on the Settings surface direction — highest priority

- Recommend a neutral, photograph-free surface for Settings and its subpages, while retaining the existing photo on browsing pages.
- Decide between the existing documented flat groups and the supplied rounded-group reference. Rounded inset groups are the closer match; approval is needed before changing the contract.
- Preserve the app's hamburger, section navigation and current custom compact parent-return pattern. The screenshots do not justify redesigning app-wide navigation.
- Do not add a profile/account card or Bluetooth-style illustration without a real application workflow.

Files: `cmd/places/main.go`, `cmd/places/settings.go`, `ui/ui.go`, `docs/design-system.md`.

### 2. Establish shared layout and typography tokens

- Introduce reusable content-rail, group-inset, row-padding, row-height, group-gap and optional group-radius tokens.
- Align Settings title, groups and form pages on one rail; center that rail at wider widths rather than stretching settings into a dashboard.
- Make row text explicitly 17px-equivalent and retain 34px-equivalent root titles.
- Unify settings headings and form legends: sentence case, muted semibold, aligned with row text.
- Keep footer/help smaller and regular; use accessible secondary colors rather than copying faint screenshot grays.
- Remove title/section background patches on the neutral Settings surface.

Files: `ui/assets/app.css`, `ui/templates/page.html`.

### 3. Standardize settings rows

- Define common row anatomy for navigation, information, switch, slider and selected-choice rows.
- Give leading icons a consistent optional tile slot; omit it where it adds no meaning. Support the same slot on preference rows if needed.
- Align separators with the label column for icon rows and the content inset for plain rows.
- Give values a bounded trailing region. Wrap meaningful text before hiding it; allow rows to grow at larger text sizes.
- Keep accessories stable in size and spacing. Disclosure means navigation; a check means selection; a switch means an independent preference.
- Add a semantic enabled-switch color token, including dark and high-contrast variants.
- Retain visible pressed, keyboard-focus, disabled, saving and failed states.

Files: `ui/ui.go`, `ui/templates/page.html`, `ui/assets/app.css`, `ui/ui_test.go`.

### 4. Improve settings detail pages

- Add an explicit large/compact title presentation. Defaults and other short choice pages should open with a centered compact title, not a second large title below it.
- Center the compact title relative to the toolbar, not just remaining flex space; asymmetric controls must not shift it.
- Keep an accessible `h1` even if it is visually represented in compact navigation. Ensure the scroll-title enhancement respects this mode.
- Present category choices as full-width rows with trailing checkmarks backed by native radio inputs.
- Preserve explicit Save/Cancel and dirty-form protection for category defaults. Do not introduce immediate saving as a visual-only change.
- Consider the Bluetooth-style introduction group only when a future setting needs a substantial explanation and primary control.

Files: `ui/ui.go`, `ui/templates/page.html`, `ui/assets/app.css`, `ui/assets/app.js`, `cmd/places/settings.go`.

### 5. Reduce explanatory clutter

- Keep a short shared statement: “Preferences save automatically.”
- Move translucency instructions and accessibility precedence next to that control or into its own concise footer.
- Show Apply instructions only in the no-JavaScript presentation; retain real Apply buttons as the fallback.
- Preserve the current three-stop translucency preference and its persistence/rollback behavior.
- Do not add Settings search for a handful of preferences. Revisit when the information architecture grows; do not copy bottom search on top of the existing tab bar.

Files: `cmd/places/main.go`, `ui/templates/page.html`.

### 6. Verify before wider rollout

- Compare root Settings, defaults and Components at 390px and 402px portrait, narrow 320px, landscape and a regular-width viewport.
- Capture light/dark, default/opaque material, larger text, keyboard focus, long labels/values and selected/unselected states.
- Verify no horizontal overflow, no clipped labels, aligned separators/accessories, and visibility of the last row above bottom navigation.
- Exercise save success/failure, rollback, reload, no-JavaScript Apply, form validation, direct links and Back/Forward.
- Check compact-title and large-title scrolling separately, including Reduced Motion.
- Use `go build ./...` and `go test ./...` for implementation checks. Add rendering tests for title variants, row accessories and radio semantics.
- Physical iPhone Safari/Home Screen checks remain required for safe areas, keyboard, VoiceOver and anchored navigation.
- Present before/after images for user approval; do not mark a native-fidelity baseline approved from source review or desktop screenshots alone.

## Scope and acceptance

First delivery: Settings surface, content rail, typography and row alignment. Second delivery: compact detail titles and checkmark choices. Search relocation, new account features and app-wide navigation redesign are out of scope.

Success means a calmer, more coherent hierarchy with predictable controls—not a pixel-identical clone of Apple Settings. The approved rounded-group direction is now reflected in `design-system.md`.
