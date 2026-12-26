import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  test: { exclude: ["e2e/**", "node_modules/**"], maxWorkers: 1 },
  server: {
    proxy: {
      "/api": {
        target: "http://127.0.0.1:9876",
        changeOrigin: true,
        headers: { Origin: "http://127.0.0.1:9876" },
      },
    },
  },
});
