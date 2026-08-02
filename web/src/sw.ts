/// <reference lib="webworker" />
/// <reference types="vite-plugin-pwa/client" />
import { ExpirationPlugin } from "workbox-expiration";
import { cleanupOutdatedCaches, createHandlerBoundToURL, precacheAndRoute } from "workbox-precaching";
import { NavigationRoute, registerRoute } from "workbox-routing";
import { NetworkOnly, StaleWhileRevalidate, CacheFirst } from "workbox-strategies";

declare let self: ServiceWorkerGlobalScope;

precacheAndRoute(self.__WB_MANIFEST);
cleanupOutdatedCaches();

registerRoute(
  new NavigationRoute(createHandlerBoundToURL("/index.html"), {
    denylist: [/^\/api\//],
  }),
);

const apiExpiration = (maxEntries: number) =>
  new ExpirationPlugin({ maxEntries, maxAgeSeconds: 60 * 60 * 24 * 7 });

// Item threads have their own expiration: the backend caches item detail for
// itemTTL (10 minutes), so a 600s CacheFirst window keeps the SW and backend
// TTLs aligned. See docs/adr/0007-miss-only-item-rate-limiting.md and ticket 08
// for the ship-ordering rule that gates this behind the miss-only rate limiter.
const itemExpiration = new ExpirationPlugin({
  maxEntries: 80,
  maxAgeSeconds: 600,
});

registerRoute(
  ({ url }) => url.pathname.startsWith("/api/section/"),
  new StaleWhileRevalidate({
    cacheName: "api-section",
    plugins: [apiExpiration(50)],
  }),
);

registerRoute(
  ({ url }) => url.pathname.startsWith("/api/topics/"),
  new StaleWhileRevalidate({
    cacheName: "api-topics",
    plugins: [apiExpiration(50)],
  }),
);

registerRoute(
  ({ url }) => url.pathname.startsWith("/api/item/"),
  new CacheFirst({
    cacheName: "api-item",
    plugins: [itemExpiration],
  }),
);

registerRoute(
  ({ url }) =>
    url.pathname.startsWith("/api/search") || url.pathname.startsWith("/api/favicon/"),
  new NetworkOnly(),
);

self.addEventListener("message", (event) => {
  if (event.data && event.data.type === "SKIP_WAITING") {
    void self.skipWaiting();
  }
});

self.addEventListener("activate", (event) => {
  event.waitUntil(self.clients.claim());
});
