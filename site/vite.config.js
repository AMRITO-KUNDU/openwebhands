import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  // Vercel detects Vite on its own and expects dist/; nothing else to configure.
  build: { outDir: "dist", sourcemap: false },
});
