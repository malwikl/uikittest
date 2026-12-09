# Local Go PWA UI framework

Build a minimal, reusable UI layer for Go server applications. The saved-places PWA is a demo of the framework. Build and run locally, serve assets from the Go app, and keep demo routes, data, persistence, and service-worker policy separate from the reusable package.

## 1. App shell and navigation

- Use `net/http`, `html/template`, and embedded CSS and icons. Build with the Go toolchain; use semantic HTML and progressive enhancement, with no external assets or frontend build step.
- Render a labeled tab bar with real links to **Home**, **Explore**, and **Settings**. Use `aria-current="page"` for the current destination and keep the owning section visually active on detail pages. Preserve deep links, reloads, and browser Back/Forward.
- Float the tab bar over content at the bottom on iPhone-sized layouts, above the safe area. Stack icons above labels in portrait and place them beside labels in wide, short layouts. Move the bar near the top at regular widths. Leave room to scroll the last item and keyboard focus clear of the bar.
- Place a hamburger at the top left on main and detail pages. It opens a labeled list of detail destinations. Show a shell **Back** button only when there is a meaningful level to return to; a directly opened detail page falls back to its parent section.
- Show page actions and search only on main pages. Keep priority actions visible when space allows and put the rest behind a labeled **More** (`…`) button. On narrow screens, all actions can move into More. Use links for destinations and native buttons or forms for commands. Menus support touch, keyboard, Escape, and focus restoration.
- Start search as a magnifying-glass button. Opening it focuses a labeled field; on narrow screens it expands onto a full-width row. Clearing the query restores unfiltered results, collapses the field, and returns focus to the button. Keep search usable with a GET form; enhance with live results when practical.
- Define shared tokens for typography, spacing, focus, color, and glass. Approximate regular Liquid Glass with translucency, backdrop blur, and a subtle edge on navigation and control surfaces. Use standard surfaces in the content layer, a visible selected shape as well as color, and an opaque fallback when blur is unavailable or reduced transparency is requested where supported.
- Add a web app manifest, local icons, and a demo-owned service worker that caches only public demo content and assets. Serve on loopback by default. For physical iPhone service-worker testing, use a trusted HTTPS origin on the local network.

## 2. Browse and read

- Add reusable page titles, section headings, and list rows with a title, optional thumbnail, and short subtitle.
- **Explore** shows demo places and opens their detail pages. **Home** shows saved places. An **All / Saved** segmented control filters Explore. At wider widths, the same list and detail components can appear side by side.
- Keep detail pages focused on content. Use Back, the hamburger, and the tab bar for navigation; keep search and actions on main pages.

## 3. Add, save, and configure

- Open **Add Place** from the main toolbar. Use a bottom sheet on iPhone and a centered form on wider screens. Include a name field, category picker, optional notes, **Cancel**, and **Add**. Show validation beside the affected field and restore focus when the sheet closes.
- Offer **Save** and **Remove from Saved** on main-page rows. Persist demo changes locally so saved and added places can be found after reload.
- Add a labeled **Show thumbnails** switch to the Settings list to demonstrate a preference that affects the browse views.

## 4. Handle real app states and verify

- Give an empty saved list a link to Explore and no-results search a way to clear the query. Show save feedback inline, offer **Undo** after removal, and explain failed or offline actions where they occur. Show progress for genuinely pending work and reserve alerts for critical decisions.
- Verify the full flow: browse, search, open a detail, go back, save or add a place, and find it after reload. Check direct detail links, browser Back/Forward, hamburger and More behavior, and read-only access to cached demo content after the first successful load.
- Verify iPhone portrait and landscape, a wider layout, and iOS Home Screen mode. Check light and dark appearance, contrast over scrolling content, reduced motion and transparency where supported, larger text, visible keyboard focus, VoiceOver, and minimum 44 × 44 CSS px touch targets.
- During implementation, add root `AGENTS.md` to record local-only builds and serving, the demo/framework boundary, the main/detail rules, and Apple HIG as the reference for each component. Extend the framework one control at a time when a workflow needs it.

## Apple references

- Sample apps: [Landmarks with Liquid Glass](https://developer.apple.com/documentation/swiftui/landmarks-building-an-app-with-liquid-glass), [Destination Video tab navigation](https://developer.apple.com/documentation/swiftui/enhancing-your-app-content-with-tab-navigation), and [Food Truck](https://developer.apple.com/documentation/swiftui/food-truck-building-a-swiftui-multiplatform-app).
- Shell: [Tab bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars), [Materials](https://developer.apple.com/design/human-interface-guidelines/materials#Liquid-Glass), [Toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars), and [Search fields](https://developer.apple.com/design/human-interface-guidelines/search-fields).
- Controls and states: [Lists and tables](https://developer.apple.com/design/human-interface-guidelines/lists-and-tables), [Segmented controls](https://developer.apple.com/design/human-interface-guidelines/segmented-controls), [Sheets](https://developer.apple.com/design/human-interface-guidelines/sheets), [Toggles](https://developer.apple.com/design/human-interface-guidelines/toggles), and [Feedback](https://developer.apple.com/design/human-interface-guidelines/feedback).
