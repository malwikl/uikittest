# Visual fidelity review

## Status

**Implementation checks are not final design approval.** Current review uses desktop Chromium and compact iframe viewports. Physical iPhone Safari, safe-area/keyboard behavior, Home Screen mode, VoiceOver, native motion recordings, and user approval remain required. Do not describe this implementation as pixel-identical Liquid Glass or mark the plan’s visual/motion acceptance gates complete.

## Official reference board

Reviewed 2026-12-06:

- [Apple Tab bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars): current page identifies June 8, 2026 art/terminology updates and Liquid Glass guidance.
- [Portrait/landscape tab-bar illustration](https://developer.apple.com/tutorials/images/com.apple.HIG/tab-bar-landscape@2x.png): capsule perimeter, rounded selected item, icon/label spacing, blue selection, compact portrait labels, horizontal landscape items.
- [Tab-bar anatomy](https://developer.apple.com/tutorials/images/com.apple.HIG/tab-bar-anatomy-callouts@2x.png).
- [Apple Lists and tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables).
- [Grouped disclosure-list illustration](https://developer.apple.com/tutorials/images/com.apple.HIG/disclosure-indicator-in-list@2x.png): opaque rounded group, separators, primary label/secondary value, trailing stroked disclosure.
- [Materials](https://developer.apple.com/design/human-interface-guidelines/materials), [Motion](https://developer.apple.com/design/human-interface-guidelines/motion).
- [Landmarks with Liquid Glass](https://developer.apple.com/documentation/swiftui/landmarks-building-an-app-with-liquid-glass): native sample for a subsequent recording comparison.

Apple's schematic art is a structural/appearance reference, not a complete dimensioned production specification. Compare device screenshots/recordings from official samples at matching scale before freezing approved baselines.

## Checks completed

- `go build ./...`, `go vet ./...`, and `go test -race ./...` pass.
- Desktop browser checks: independent preference save, saved default category used by Add, Add flow, server-side Edit validation, retained notes and focused linked error summary.
- Search: Return submits; X restores all results while keeping input focus; focus leaving the search collapses it.
- Popup hit-testing confirms the hamburger menu is above page content.
- Compact layout at 390 CSS px: no horizontal overflow; tab targets 56px tall and switch hit boxes 44px tall.
- Settings Lighthouse accessibility and best-practices scores were 100. This automated result does not replace VoiceOver or physical-device checks.
- Actual scrolled-content comparison exposed and corrected a backdrop-root issue, not just a color/opacity mismatch.
- Script-disabled iframe check: settings keep visible Apply buttons without the enhancement class.
- Light/dark compact and horizontal-item landscape layouts were rendered and inspected. Dark mode used the embedded frame's color-scheme preference, not an injected replacement theme.

Candidate captures (not approved baselines), at 2× pixel scale with the surrounding test frame visible:

- [Compact light, 390 × 580 CSS px](visual/settings-compact-light-candidate.jpeg)
- [Compact dark, 390 × 580 CSS px](visual/settings-compact-dark-candidate.jpeg)
- [Landscape light, 740 × 390 CSS px](visual/settings-landscape-light-candidate.jpeg)

The shorter compact captures deliberately keep the floating material inside the browser's visible capture region; the 390 × 844 layout was also checked for overflow and target geometry.

## Nature-photo translucency check

The demo now bundles Luca Bravo's forest/lake photograph from Unsplash locally. It sits behind the actual app, with readable opaque content surfaces and a top readability scrim. No external image request is needed at runtime; the photo is included in the public offline cache.

Settings → Appearance has a three-stop slider: **More translucent / Balanced / Reduced**. Balanced retains the prior 62% material; More uses a 32% base material opacity, not reduced opacity on text/controls; Reduced uses opaque surfaces with backdrop blur disabled. The slider previews on input, persists on change, provides descriptive accessible value text and has a no-JavaScript Apply fallback. System reduced-transparency/contrast settings remain authoritative.

Browser checks completed:

- Keyboard Arrow Left changes Balanced to More, saves, and survives navigation/reload.
- End selects Reduced: computed surface is opaque and computed backdrop filter is `none`.
- A simulated failed preference request rolls the slider, material and accessible value back to the last confirmed state, announces failure, and re-enables retry.
- The middle stop was restored after testing.
- The photo loaded at 1800px width and was found in the service-worker cache.
- A script-disabled frame retains the slider and its visible Apply button.
- Light/dark screenshots show actual photograph tint and blur in the tab bar, while row content remains opaque.

New candidate captures (same compact test-frame methodology, not approved native-device baselines):

- [Nature photo and slider](visual/nature-translucency-slider-candidate.jpeg)
- [More translucent, light](visual/nature-more-translucent-light-candidate.jpeg)
- [More translucent, dark](visual/nature-more-translucent-dark-candidate.jpeg)

Earlier neutral-background captures remain useful historical comparisons, not the current background or settings layout.

## Scrolling header and compact navigation

- The top navigation shell is sticky. The large view title fades into a compact contextual title as it crosses below the header; the header samples content beneath a masked, fading lower edge.
- Only opacity/transform change during scrolling; no per-frame blur animation or named glass ancestor is introduced.
- Reduced Motion removes title travel; reduced transparency/high contrast use an opaque header.
- Header size updates the page's top scroll clearance. Local preference changes do not replace the view to update navigation.
- The main tab bar sizes to content: the 390px test viewport measured 238px with labels and 166px with icons only.
- Show tab labels is persisted, uses a native switch with Apply fallback, and preserves link names when labels are visually hidden.
- Secondary views show a single parent-section return pill, 16px from the leading edge in the compact test viewport, with query/filter context retained.
- Main views retain all three section destinations. The compact secondary pattern is a requested custom adaptation, not claimed as standard native persistent tabs.
- Browser geometry checks verified pinned header top = 0 after scrolling, compact title opacity = 1, large title opacity = 0, and a single parent destination.
- Candidate: [Pinned header and content-sized tabs](visual/pinned-header-content-tabs-candidate.jpeg). Final native-device/motion sign-off remains open.
- Candidate: [Compact parent-section return pill](visual/compact-parent-navigation-candidate.jpeg), with monochromatic foreground for legibility over the photo.

## Discrepancy log

| Finding | Severity | Change/status |
| --- | --- | --- |
| Previous green decorative backgrounds/tinted content drifted from the neutral grouped reference | High | Removed gradients; introduced neutral system-like light/dark content tokens and restrained blue accent. |
| Navigation labels wrapped in regular-width capsule | High | Intrinsic regular-width sizing and unbreakable normal tab labels; compact items remain content-driven. |
| Tab perimeter and selected region were too rectangular | High | Capsule silhouette, rounded selected item, revised padding/typography. |
| Outline main navigation symbols differed from Apple's filled-icon preference | Medium | Added original filled navigation icons; no bundled SF Symbols. |
| Dialog used the same glass treatment as navigation | High | Dialog content now opaque. |
| Settings lacked grouped row anatomy | High | Added grouped surfaces, inset separators, value/disclosure alignment and section footers. |
| Text-glyph disclosure shape differed from reference | Medium | Replaced with stroked SVG disclosure. |
| Enlarging switch hit area accidentally enlarged visible checked track | High | Transparent hit-area borders plus background-color-only state change; visible track remains 32px, interactive box is 44px tall. |
| White selected region disappeared against opaque fallback | High | Explicit contrasting selected background for opaque/no-blur/reduced-transparency modes. |
| Hamburger popup could fall behind content's view-transition stacking context | High | Explicit navigation/content stacking layers; open popups stack above the tab bar. |
| Search had redundant Search/Clear text actions | Medium | Return-only submission and an inline circled-X clear control; collapse on focus leaving search. |
| Switch track corner radius depended on the enlarged hit-box geometry | High | Separate pill track and circular thumb pseudo-elements inside a transparent 44px hit box. |
| Navigation looked too opaque in normal mode | High | Lower-opacity regular material, restrained edge lighting and stronger backdrop saturation; Reduce transparency still intentionally disables glass. |
| Header transition capture isolated the glass backdrop, letting sharp text show through instead of blurring | High | Removed ancestor capture; name the tab bar itself and leave the parent shell unnamed. Verified over actual scrolling settings content. |
| Browser glass cannot reproduce native adaptive refraction/lighting | Platform limitation | Documented approximation; native fidelity still needs review over scrolling content on iPhone. |
| Motion pacing has not been compared against an official native-app recording | Open | Shared web tokens and progressive enhancement implemented; recording comparison/sign-off pending. |

## Repeatable review procedure

1. Build/test, then serve on loopback with an isolated `-data` file. Do not change the user's saved places to generate test states.
2. Compare the actual app against the board side by side. Record platform/browser, viewport, pixel scale, theme and state. A compact iframe is a layout check, not an iPhone emulation.
3. Check tab silhouette/height/width, safe-area placement, label baseline, icon weight, spacing, selected shape, tint, edges/shadow, material over scrolling light/dark/busy content. Check toolbar/search/Back and the regular-width top bar against iPad guidance separately.
4. Compare grouped settings, forms, errors, focus, selected/pressed/disabled states and sheet geometry. Test long content and zoom without truncating important labels.
5. Capture portrait, landscape and regular-width screenshots; compare light/dark and opaque fallback. Store candidate captures in `docs/visual/` with descriptive names. Only user-approved captures become regression baselines.
6. Record running-app transitions and compare against an official native reference: peer-tab fade, hierarchy forward/Back, sheet presentation/dismissal, interruption and reduced motion. Static screenshots cannot accept motion.
7. Record remaining mismatches, correct high-impact ones, and present comparison images to the user. Do not label pending physical-device or user review as passed.

## Settings screenshot-reference adjustment

The user approved the direction in [settings layout plan](settings-layout-plan.md). The reference board now also includes their root Settings, Bluetooth detail and label-selection screenshots. These establish neutral backgrounds, rounded opaque groups, muted headings, aligned row accessories, inset separators and distinct root/detail title presentations.

Implemented in shared UI components:

- Narrow content rail and explicit compact title mode, preserving the concurrent title/subtitle and toolbar improvements.
- Rounded group tokens shared by settings lists and grouped forms; 17px-equivalent row text and sentence-case section headings.
- Optional common icon tiles for links, information and switches; label-aligned separators and bounded wrapping values.
- Green enabled-state switches with 44px hit areas and ordinary 52px preference rows.
- Native radio choices with an opt-in checkmark presentation, visible focus, disabled state and forced-colors fallback.
- Neutral Settings/subpage background; browsing retains the photo.
- Associated slider help and separate enhanced/no-JavaScript footer instructions.

Browser verification used isolated demo data at loopback port 8093, not the user's saved places:

- Root and defaults: 320/402/740/1024px widths, light/dark, normal/doubled root text size; no horizontal overflow in 32 combinations. The 740px check used a 390px-high landscape viewport.
- Earlier 390px and 320px Components checks also had no horizontal overflow.
- Compact title center matched toolbar center; exactly one semantic page heading remained.
- Arrow Down moved native radio selection, moved the visible checkmark and displayed the 2px row focus ring.
- Explicit Save persisted the selected default and returned to Settings.
- Script-disabled sandbox showed all three Apply buttons and fallback instructions; automatic-save help was hidden.
- `go build ./...`, `go vet ./...`, and `go test -race ./...` passed.

Current side-by-side candidate captures (390 × 844px iframe views, with the surrounding desktop test surface visible):

- [Settings and defaults, light](visual/settings-reference-layout-light-candidate.jpeg)
- [Settings and defaults, dark](visual/settings-reference-layout-dark-candidate.jpeg)

Remaining differences/limits: the translucency slider is a demo-specific control absent from the Apple screenshots; Save/Cancel intentionally differs from immediate-selection settings; no account hero or Bluetooth introduction was added without a workflow; the custom parent-return pill remains. Native glass optics, physical iPhone safe areas/keyboard/VoiceOver, motion comparison and final user visual approval are still open.
