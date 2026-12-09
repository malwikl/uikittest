# Forms preview review

References: Apple HIG [Lists and tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [Pickers](https://developer.apple.com/design/human-interface-guidelines/pickers), [Toggles](https://developer.apple.com/design/human-interface-guidelines/toggles), and [Pull-down buttons](https://developer.apple.com/design/human-interface-guidelines/pull-down-buttons).

## Text and labels: screenshot comparison

Reviewed Apple's actual [iOS text-field screenshot](https://developer.apple.com/tutorials/images/com.apple.SwiftUI/TextField-prompt-2@2x.png) from the [TextField documentation](https://developer.apple.com/documentation/swiftui/textfield), and [iOS grouped-form screenshot](https://developer.apple.com/tutorials/images/com.apple.SwiftUI/SwiftUI-Form-iOS@2x.png) from the [Form documentation](https://developer.apple.com/documentation/swiftui/form).

The text-field example has compact rows with visible prompts rather than tall empty blocks. The form example distinguishes primary row text, secondary values, and small section headers. The preview now uses 17px primary text, persistent leading labels, explicit prompts for empty inputs, and 13px secondary section headers. Multiline text keeps its own persistent label and prompt. Placeholder and supporting text use the opaque secondary-text color, not low-opacity primary text.

Apple's [Text fields HIG](https://developer.apple.com/design/human-interface-guidelines/text-fields) recommends hints and allows separate labels to retain context after typing. Retaining those labels is intentional; the preview does not copy Apple's placeholder-only screenshot at the expense of accessibility. Text and placeholder colors are checked against the actual opaque cell background.

Browser verification: no horizontal overflow at 320, 425, 768, and 1024 CSS px. Ordinary short text-entry rows are 44px tall. Filling the email field preserves its visible label. Measured label/prompt contrast is 17.01:1 / 5.99:1 in light mode and 15.63:1 / 7.69:1 with dark-theme rules enabled in an isolated test frame (not OS-level dark-mode emulation).

- Round the grouped surface (12 CSS px), not each cell or input. Headers and supporting group text sit outside the surface.
- Inset separators and row content equally, 16 CSS px on both sides. Only draw separators between entries, not after the last choice. Use one physical pixel at common 1×/2×/3× display densities.
- Keep the actual HTML select, date/time, radio, and checkbox controls. The browser owns picker presentation. A 16×20px decorative up/down arrow replaces only the select's closed-state glyph, reserving 28px so the selected text doesn't touch it. It is pointer-transparent and hidden from accessibility APIs; forced-colors mode restores the browser's own arrow. Inline single/multiple choice lists have native selection marks, not dropdown indicators.
- Radio/checkbox glyphs occupy 20 CSS px, vertically centered in labels at least 44 CSS px high, with a consistent 16 CSS px trailing inset. These web measurements are implementation choices, not exact dimensions prescribed by HIG.
- Place switch and checkbox controls beside their labels. The existing switch remains a styled semantic checkbox and uses the same accent token as sliders, selections, and actions in both themes; other selection controls retain native appearance.
- Form focus/error rings are 2px wide and inset 2px inside their controls, so they don't overlap separator lines. Keyboard focus remains visible and distinguishable from validation errors.
- Detail toolbars do not inherit the parent's destination hamburger. Back is an accessible icon-only link. Actions can be supplied independently on main or detail pages.
- Pointer-driven search dismissal must happen after the target receives its click; keyboard focus departure still dismisses search.

Verification uses the desktop app's Chromium browser. Physical iPhone/Safari picker presentation and VoiceOver remain device checks; Chromium cannot certify their rendering.
