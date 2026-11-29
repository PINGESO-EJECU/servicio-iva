import react from "@vitejs/plugin-react"
import { defineConfig } from "vitest/config"

export default defineConfig(({ mode }) => ({
  plugins: [react()],
  assetsInclude: ["**/*.xlsx"],
  publicDir: mode === "docker" ? false : "public",
  server: {
    host: "127.0.0.1",
    port: 5170,
    strictPort: true,
  },
  test: {
    environment: "jsdom",
    coverage: {
      provider: "v8",
      include: ["src/**/*.{tsx,ts}"],
      exclude: ["**/*.d.ts", "**/*.test.{ts,tsx}"],
      reporter: ["text", ["lcov", { projectRoot: "../.." }]],
      reportsDirectory: "./coverage",
    },
  },
}))
