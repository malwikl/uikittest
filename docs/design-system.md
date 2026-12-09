# UI design contract

Apple’s [Human Interface Guidelines](https://developer.apple.com/design/human-interface-guidelines) are the primary reference. This is a semantic HTML, Go-rendered PWA, not UIKit: native input pickers and browser navigation keep their platform behavior. CSS provides an approximation of Liquid Glass, not Apple's native optical rendering.

## Layers and tokens

- **Content:** grouped surfaces, readable text, inset separators, ordinary form fields. Apple permits standard materials (including standard translucency) within this layer, but not general Liquid Glass cards/fields. This demo deliberately chooses opaque reading/form surfaces for legibility over its photograph.
- **Navigation:** floating tab capsule, toolbar controls, and menus can use regular translucent material. Sheets use an opaque content surface.
- **Transient control exception:** Apple allows an active slider/switch's interactive element to take on a Liquid Glass appearance. Its label, row and whole form still belong to content; this does not promote the control into global navigation or justify a glass list.
- **Material variants:** the more-translucent web setting is an opacity adjustment, not an implementation of Apple's native clear variant. Text-heavy menus retain regular material. Clear Liquid Glass is for suitable rich-media contexts with separate contrast/dimming decisions, not a global replacement for regular glass.
- `ui/assets/app.css` owns semantic background/surface/text/muted/accent/selected/edge/danger/switch/focus colors, glass appearance, 44px target size, system font, and shared motion tokens.
- Use the platform font stack; icons are original SVG drawings, not redistributed SF Symbols.
- The hamburger is icon-only visually and retains an accessible name; the toolbar does not repeat the app name beside it.
- The tab bar sizes to its content. A persisted Show tab labels preference compacts it to icons; visual hiding preserves accessible link names. Size changes animate briefly unless Reduced Motion is enabled.
- Labels remain on by default, following Apple's discoverability guidance; icons-only is an explicit user preference.
- Main views show all tabs; secondary views show a compact parent-section return pill at bottom left, respecting label visibility and preserving the parent query/filter URL. This is a user-requested custom navigation adaptation, not Apple's standard persistent full-tab-bar pattern; the accessibility region is named Back to section.
- Glass uses translucent fill, backdrop blur and a soft elevation shadow, without white perimeter borders, inset highlights or a highlight gradient. High-contrast/opaque accessibility treatments remain available.
- Grouped settings use 17px-equivalent semibold section headings, distinct from smaller secondary footer/help text; do not style headings as tiny footer captions.
- Settings lists and grouped forms use rounded inset groups, not individual rounded rows. Shared group radius, row inset, height and spacing tokens keep reusable controls aligned. Groups are opaque, borderless and shadow-free; section spacing, muted headings and inset separators provide hierarchy.
- Dark appearance follows the system. Settings has a persisted three-position translucency slider: More translucent (left), Balanced/current material (middle), and Reduced/opaque (right). OS reduced-transparency/contrast queries and missing blur support still force opaque surfaces. Selection remains visible without transparency.
- Do not add a competing visual vocabulary per page. Any exception needs a reference and an explicit web-adaptation explanation.

## Component/reference map

| Component | Apple reference | Web implementation |
| --- | --- | --- |
| Main navigation | [Tab bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars), [Materials](https://developer.apple.com/design/human-interface-guidelines/materials) | Real links, active section on details, icon + label, capsule, selected region. Bottom at compact widths; near top at regular widths per iPadOS guidance. |
| Toolbar/actions | [Toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), [Menus](https://developer.apple.com/design/human-interface-guidelines/menus) | Main pages own actions/search; details retain parent Back. Native disclosure menus with focus/Escape handling. |
| Search | [Search fields](https://developer.apple.com/design/human-interface-guidelines/search-fields) | Closed: icon pill. Open: one field with leading search icon, editable text and trailing circled X; no separate pill. Return submits; progressive live results; clear retains field focus; leaving search collapses it without discarding the active query. |
| Grouped settings | [Lists and tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [Toggles](https://developer.apple.com/design/human-interface-guidelines/toggles) | `SettingsGroup` / `SettingsRow`; navigation links, information rows, independent switches, section footers. No nested interactive rows. |
| Text entry | [Text fields](https://developer.apple.com/design/human-interface-guidelines/text-fields), [Text views](https://developer.apple.com/design/human-interface-guidelines/text-views) | `Field`, visible labels, hints, typed inputs, autocomplete/input mode, constraints, textarea, disabled/read-only/error states. |
| Choices | [Pickers](https://developer.apple.com/design/human-interface-guidelines/pickers), [Segmented controls](https://developer.apple.com/design/human-interface-guidelines/segmented-controls) | Structured option values/labels; native select, radio/checkbox lists, fieldset/legend. Segments remain navigation links. |
| Values | [Date pickers](https://developer.apple.com/design/human-interface-guidelines/date-pickers), [Sliders](https://developer.apple.com/design/human-interface-guidelines/sliders), [Steppers](https://developer.apple.com/design/human-interface-guidelines/steppers) | Native date/time, number with min/max/step, range with visible output. Gallery dates/times are explicitly local, not UTC timestamps. |
| Form presentation | [Sheets](https://developer.apple.com/design/human-interface-guidelines/sheets), [Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons) | Responsive task sheets: large bottom sheet on compact screens, bounded centered form on wide screens, short-viewport adaptation. Cancel top-leading; one prominent Save/Add top-trailing. Shared dirty-dismiss guard and full-page fallback. Existing Edit/default routes remain full pages; gallery demonstrates cookbook editing. |
| Alerts and choices | [Alerts](https://developer.apple.com/design/human-interface-guidelines/alerts), [Action sheets](https://developer.apple.com/design/human-interface-guidelines/action-sheets) | Centered explicit-choice alerts; compact action rows with separators and distinct Cancel spacing. Choices sit at bottom on compact screens, anchored/centered on wide screens. No destructive default action. |
| Tab badges | [Tab bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars) | Icon-anchored red count/attention badge, exact accessible count, visual 99+ cap. Remains visible with hidden labels; state and updates belong to applications. |
| Feedback | [Feedback](https://developer.apple.com/design/human-interface-guidelines/feedback), [Accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility) | Linked error summary, field errors, preserved values, live statuses, saving/failed/retry, empty and offline states, undo. |
| Foundations | [Layout](https://developer.apple.com/design/human-interface-guidelines/layout), [Typography](https://developer.apple.com/design/human-interface-guidelines/typography), [Color](https://developer.apple.com/design/human-interface-guidelines/color), [Icons](https://developer.apple.com/design/human-interface-guidelines/icons) | Shared tokens, system typography, adaptive content widths, safe areas, accessible focus and touch targets. |
| Transitions | [Motion](https://developer.apple.com/design/human-interface-guidelines/motion) | Cross-document View Transitions when supported; native navigation otherwise. See below. |

## Forms and application boundary

`ui.Form` owns reusable field rendering, groups, labels, hints, IDs and error summaries. Set a unique `Form.ID`; field and option IDs are scoped to it. Explicit `Field.Kind` chooses the control. `ui.Option` separates a submitted value from its display label.

`cmd/places/` owns validation, routes, persistence and private data. Mutations use POST behind Go's cross-origin protection. Native browser validation assists; server validation is authoritative. Failed writes do not publish partial state. Edits to public catalog entries are private local overrides; offline snapshots continue to render the original public catalog only.

Switches and preference sliders save independently using progressive enhancement, announce saving/success/failure, and roll back to the confirmed value on failure. The translucency slider previews material changes during input and saves on change; its three stops have accessible value text. Without JavaScript, each preference has an Apply button. Related defaults use explicit Save. Add/Edit retain values on server failure. Navigation away from changed forms asks before discarding; browser-exit warnings are best-effort.

The demo supplies `Page.Background` with its locally bundled, credited nature photograph. The generic UI renders it as a fixed decorative backdrop; content remains on opaque surfaces and only appropriate navigation surfaces change translucency. No photograph is hotlinked or owned by the UI package.

Settings and its subpages deliberately omit the photograph, using the neutral grouped background. `Page.Narrow` constrains the page title, groups and forms to a centered readable rail; it does not change toolbar button placement. The framework header uses its own shared `--header-width` rail across every section. `Page.CompactTitle` starts short detail pages with a centered toolbar title while retaining one visually hidden semantic page heading; optional title subtitles remain supported. Large-title pages retain the scrolling handoff. On iPad/desktop-sized viewports the masked glass header gradient remains visible at rest, including short pages and layouts with independently scrolling panes. Accessibility material fallbacks remain authoritative.

`SettingsRow.Icon` supplies the same optional icon tile on navigation, information and switch rows. Icon-bearing separators align to the label column. Values wrap in a bounded trailing region rather than displacing labels or accessories. Enabled switches use a semantic green state token, separate from blue navigation/selection.

`Field.ChoiceStyle = "checkmark"` optionally presents radio choices as full-width list rows. Native inputs retain keyboard, required, disabled and submission semantics; decorative checkmarks are hidden from assistive technology. Forced Colors restores visible native inputs. A checkmark never changes a form's explicit Save/Cancel behavior. Slider hints are associated with their inputs; `SettingsGroup.FallbackFooter` provides no-JavaScript-only Apply instructions.

The gallery at `/settings/components` uses the actual production templates. It is explicitly unsaved, never uploads, and does not submit without enhancement. Password authentication, attachment upload/preview/progress, advanced tables/editors, and specialized controls remain workflow-driven additions, not pretend working features. Do not send sensitive example values just to demonstrate a control.

## Motion matrix

These are shared **web tuning values**, not claims about undocumented Apple timings. Final native-example motion sign-off remains pending.

| Transition | Behavior | Token |
| --- | --- | --- |
| Peer tabs/filters | Subtle crossfade; selected tab snapshot moves to its new location | 160ms outgoing / 280ms incoming |
| List → detail → edit | Short directional incoming translation + fade; shell stays stable | 280ms, `.2,.8,.2,1` |
| Parent Back | Reverse-direction incoming translation + fade | 280ms |
| Sheet open/close | Short upward entry/downward exit with fade; backdrop fades on entry | 320ms open / 180ms close |
| Switch/pressed/selection | Brief color/knob feedback | 160ms |

`ui/assets/navigation.js` uses `pageswap`/`pagereveal`, route depth and section, and transition types where supported. It does not intercept links or replace history with a fetch router. When types are unavailable the transition is a fade; when View Transitions are unavailable navigation is immediate. Modal navigation skips the page transition to avoid competing presentations. RTL reverses spatial entry.

Reduced motion removes spatial and decorative animations. No task waits for page animation. Verify interruptions, rapid navigation, browser Back/Forward, direct links and browser-owned gestures on target Safari versions. Do not add full-screen filter animation or expensive per-frame blur.

## Required acceptance gate

Follow [visual review](visual-review.md) before calling a component Apple-aligned. Passing semantic checks or retaining our own screenshot baseline is not enough. Compare actual screenshots to official examples, and recordings to official motion references. Record discrepancies, fix high-impact differences, and obtain user visual sign-off.

## Scrolling is part of the design system

Follow the [scrolling and anchoring contract](apple-layer-audit.md#scrolling-and-anchoring-contract): main navigation stays available, the large title collapses into contextual top navigation, and ordinary content controls scroll with their rows/groups. The shell is sticky; scrolling progressively fades the large title into a compact toolbar title and introduces a regular translucent scroll-edge surface with a fading lower edge. Reduced Motion uses an immediate title handoff without translation; opacity/contrast accessibility modes use an opaque header. Toolbar search and inline search have different attachment rules. Menus must remain attached to their trigger or dismiss; modal sheets own their scrolling content and keep their own navigation actions available.

Fixed/sticky placement, elevation and translucency are separate choices. Preserve scroll during local preference changes, restore browsing context on return, reserve clearance around anchored controls, and verify focus/keyboard behavior on physical iPhone. Header size changes update top scroll clearance. Scroll restoration, pinned sheet actions, physical-device behavior and native visual/motion approval remain separate acceptance work.
