import { defineConfig } from "vite";
import solid from "vite-plugin-solid";

// Dev-only: proxy /api to the Go backend. Production uses the shared Caddy.
export default defineConfig({
  plugins: [solid()],
  server: {
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
});
