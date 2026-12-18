import fs from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const webRoot = path.resolve(__dirname, "..")
const srcRoot = path.join(webRoot, "src")
const localesDir = path.join(srcRoot, "i18n", "locales")

function flatten(obj, prefix = "", out = {}) {
  for (const [key, value] of Object.entries(obj)) {
    const full = prefix ? `${prefix}.${key}` : key
    if (typeof value === "string") {
      out[full] = value
    } else if (value && typeof value === "object" && !Array.isArray(value)) {
      flatten(value, full, out)
    } else {
      throw new Error(`Invalid locale entry at ${full}: expected a string or nested object`)
    }
  }
  return out
}

function placeholders(message) {
  return [...message.matchAll(/\{([A-Za-z_][A-Za-z0-9_]*)\}/g)].map((match) => match[1]).sort()
}

const zh = flatten(JSON.parse(fs.readFileSync(path.join(localesDir, "zh.json"), "utf8")))
const en = flatten(JSON.parse(fs.readFileSync(path.join(localesDir, "en.json"), "utf8")))

let failed = false
const zhKeys = new Set(Object.keys(zh))
const enKeys = new Set(Object.keys(en))

const missingInEn = [...zhKeys].filter((key) => !enKeys.has(key))
const extraInEn = [...enKeys].filter((key) => !zhKeys.has(key))

if (missingInEn.length > 0) {
  console.error("Keys missing in en.json:", missingInEn)
  failed = true
}
if (extraInEn.length > 0) {
  console.error("Keys only present in en.json:", extraInEn)
  failed = true
}

for (const key of [...zhKeys].filter((key) => enKeys.has(key)).sort()) {
  if (!zh[key].trim()) {
    console.error(`Empty zh.json message for "${key}"`)
    failed = true
  }
  if (!en[key].trim()) {
    console.error(`Empty en.json message for "${key}"`)
    failed = true
  }
  const zhVars = placeholders(zh[key]).join(",")
  const enVars = placeholders(en[key]).join(",")
  if (zhVars !== enVars) {
    console.error(`Placeholder mismatch for "${key}": zh=[${zhVars}] en=[${enVars}]`)
    failed = true
  }
}

// Guard against CJK copy leaking back into React sources. Channel values and
// known host-message matchers are data contracts, not UI copy, and are kept in
// the two allowlisted files below. An inline `i18n-allow-cjk` marker can exempt
// an individual line when a future data contract needs it.
const cjkRe = /[\u3400-\u4dbf\u4e00-\u9fff\uf900-\ufaff]/
const allowLineRe = /i18n-allow-cjk/
const allowCjkFiles = new Set(["src/lib/display.ts", "src/lib/errors.ts", "src/lib/filters.ts"])

function collectSourceFiles(dir, out = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      collectSourceFiles(full, out)
    } else if (entry.isFile() && (entry.name.endsWith(".ts") || entry.name.endsWith(".tsx"))) {
      out.push(full)
    }
  }
  return out
}

const sourceFiles = collectSourceFiles(srcRoot).filter(
  (file) => !file.startsWith(localesDir + path.sep),
)
let scanned = 0
for (const file of sourceFiles) {
  const rel = path.relative(webRoot, file).split(path.sep).join("/")
  if (allowCjkFiles.has(rel)) continue
  scanned++
  fs.readFileSync(file, "utf8")
    .split("\n")
    .forEach((line, index) => {
      if (cjkRe.test(line) && !allowLineRe.test(line)) {
        console.error(`Hardcoded CJK in ${rel}:${index + 1}: ${line.trim().slice(0, 120)}`)
        failed = true
      }
    })
}

if (failed) {
  process.exit(1)
}

console.log(
  `i18n check OK: ${zhKeys.size} keys match across zh.json & en.json; placeholders verified; ` +
    `no hardcoded CJK in ${scanned} UI source files`,
)
