import { defineConfig } from "mygo-cli"

export default defineConfig({
  name: "redcat",
  slug: "redcat",
  main: "./cmd/redcat",
  identifier: "app.redcat.desktop",
  version: "0.2.0",
  copyright: "© 2026 redcat contributors",
  license: "MIT",
  devUrl: "http://127.0.0.1:5173",
  devCommand: "pnpm --filter @redcat/web dev",
  buildCommand: "pnpm --filter @redcat/web build",
  out: "build",
})
