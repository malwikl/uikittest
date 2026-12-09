const prefix = "saved-places-public-";
const cacheName = `${prefix}v32`;
const publicDetails = new Set(["cedar-park", "corner-cafe", "river-gallery"]);
const assets = new Set([
  "/ui/app.css", "/ui/app.js", "/ui/navigation.js", "/ui/navigation.css", "/ui/icons.svg", "/pwa.js",
  "/ui/swipeout.css", "/ui/swipeout.js", "/ui/dialog.css", "/ui/dialog.js", "/ui/refresh.css", "/ui/refresh.js",
  "/ui/overlay.css", "/ui/overlay.js",
  "/ui/list.css", "/ui/list.js", "/ui/list-components.js", "/ui/fields.css", "/ui/toolbar.css", "/ui/toolbar.js",
  "/manifest.webmanifest", "/nature.jpg", "/icon.svg", "/icon-180.png", "/icon-192.png", "/icon-512.png",
]);
const snapshots = ["home", "explore", "settings", "failed", "unavailable", ...publicDetails]
  .map(page => `/offline/${page}`);

self.addEventListener("install", event => {
  event.waitUntil((async () => {
    const cache = await caches.open(cacheName);
    await cache.addAll([...assets, ...snapshots].map(path => new Request(path, { cache: "reload" })));
    await self.skipWaiting();
  })());
});

self.addEventListener("activate", event => {
  event.waitUntil((async () => {
    for (const key of await caches.keys()) {
      if (key.startsWith(prefix) && key !== cacheName) await caches.delete(key);
    }
    await self.clients.claim();
  })());
});

function snapshot(path) {
  if (path === "/") return "/offline/home";
  if (path === "/explore" || path === "/settings") return `/offline${path}`;
  if (snapshots.includes(path)) return path;
  const detail = path.match(/^\/places\/([^/]+)$/);
  if (detail && publicDetails.has(detail[1])) return `/offline/${detail[1]}`;
  return "/offline/unavailable";
}

async function navigate(request, fallback) {
  try {
    return await fetch(request);
  } catch {
    const cache = await caches.open(cacheName);
    // Drop the cached response URL so relative navigation/history keeps the requested URL.
    const response = await cache.match(fallback);
    if (!response) return Response.error();
    return new Response(response.body, { headers: response.headers });
  }
}

self.addEventListener("fetch", event => {
  const request = event.request;
  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;
  if (request.mode === "navigate") {
    if (request.method === "GET") event.respondWith(navigate(request, snapshot(url.pathname)));
    if (request.method === "POST" && url.pathname.startsWith("/change/")) {
      event.respondWith(navigate(request, "/offline/failed"));
    }
  } else if (request.method === "GET" && assets.has(url.pathname)) {
    event.respondWith((async () => {
      const cache = await caches.open(cacheName);
      return await cache.match(url.pathname) || fetch(request);
    })());
  }
});
