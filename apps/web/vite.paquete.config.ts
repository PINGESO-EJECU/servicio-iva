import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

export default defineConfig({
  plugins: [react()],
  publicDir: false,
  build: {
    outDir: "paquete/dist",
    lib: {
      entry: "src/componentes/index.ts",
      formats: ["es"],
      fileName: "index",
    },
    rolldownOptions: { external: [/^react(?:\/|$)/] },
  },
})
