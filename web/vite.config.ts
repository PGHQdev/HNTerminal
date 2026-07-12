import { defineConfig } from "vite";
import solid from "vite-plugin-solid";

// Dev-only: proxy /api to the Go backend. In production Caddy does this.
export default defineConfig({
  plugins: [solid()],
  server: {
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
});
