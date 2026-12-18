import { writeFileSync } from "node:fs"
import { fileURLToPath } from "node:url"

// vite build empties dist/, but go:embed needs the directory to exist in a
// fresh checkout. An empty placeholder keeps both happy.
writeFileSync(fileURLToPath(new URL("../dist/.gitkeep", import.meta.url)), "")
