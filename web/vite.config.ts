import optimizeLocales from "@react-aria/optimize-locales-plugin";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

const target = process.env.PARCEL_API_ORIGIN ?? "http://localhost:8080";
export default defineConfig({
  plugins: [react(), optimizeLocales.vite({ locales: ["en-US"] })],
  html: { cspNonce: "__PARCEL_CSP_NONCE__" },
  build: { assetsDir: "_app", manifest: true },
  resolve: { dedupe: ["react", "react-dom"] },
  server: { proxy: { "/api/": { target, changeOrigin: true } } },
});
