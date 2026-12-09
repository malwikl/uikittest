# Saved Places PWA

The reusable framework and its demo are separate concerns. See
[framework composition and ownership](framework.md) for the application API,
navigation metadata, enhancement contracts, and compatibility boundary.

Build and run with Go 1.25 or newer:

```sh
go build ./...
go run ./cmd/places
```

Open <http://127.0.0.1:8080>. The app stores places, saved status, and preferences in `saved-places/places.json` under your OS user configuration directory. Pass `-data /path/to/places.json` to select another file.

`ui/` contains the reusable shell and controls. `cmd/places/` owns the demo and its offline content. After the service worker installs, the bundled Explore catalog and its detail pages are available offline. Changes and personal data require the local server connection.

For a physical iPhone, use `-addr <local-IP>:8080 -tls-cert <certificate> -tls-key <key>` with a certificate trusted by the phone and valid for the address you open. The browser’s loopback exception does not apply to a computer’s LAN address.

## Visual references

- [Design system and Apple reference map](design-system.md): grouped settings, field APIs, application boundaries, accessibility, and motion.
- [Apple layer audit](apple-layer-audit.md): floating Liquid Glass versus in-view content, stacking, and remaining conformance issues.
- [Visual review and open acceptance gates](visual-review.md): actual-render comparison against Apple's examples, not just conceptual compliance.
- [LiquidGlass by ybouane](https://github.com/ybouane/liquidglass) (MIT): reference for layered refraction and lighting effects. This app does not currently include its code; its CSS glass is an approximation.
- The nature backdrop is a locally bundled [photograph by Luca Bravo on Unsplash](https://unsplash.com/photos/body-of-water-surrounded-by-pine-trees-during-daytime-ESkw2ayO2As), under the [Unsplash License](https://unsplash.com/license). See `cmd/places/public/PHOTO-CREDIT.md`.

## Expanded controls

Settings now has grouped appearance preferences, a saved default category, and an unsaved component gallery at `/settings/components`. Add Place uses the shared form fields; each online place detail offers a full-page Edit Place flow. Catalog edits are private local overrides and do not enter public offline snapshots.

The nature background makes glass visible against detailed imagery. Settings → Appearance → Translucency offers **More translucent / Balanced / Reduced**; the middle position preserves the original material, the right is opaque, and the left is more translucent. The slider previews immediately and persists on release/change, with Apply as the no-JavaScript fallback. System accessibility overrides remain authoritative.

Forms include labels, hints, grouped fields, structured select/radio/checkbox choices, multiline text, typed inputs, date/time, number/range, required/read-only/disabled states, linked error summaries, and retained values after failures. Navigation and sheets have progressive transitions with reduced-motion and unsupported-browser fallbacks. Upload/authentication infrastructure remains intentionally out of scope until a real workflow needs it.

Run regression checks with `go test -race ./...`. Final iPhone and visual/motion sign-off remains open as documented in the review.
