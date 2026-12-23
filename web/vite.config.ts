import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  server: {
    // In development the Go API runs on its own port.
    proxy: { "/api": "http://localhost:3000" },
  },
});
