// Resolve the version, tag and release metadata for GitHub Actions.
//
// - Tag builds (vX.Y.Z): require the tag to match package.json version; stable release.
// - Pushes to main / workflow_dispatch: build a unique preview version from the
//   package major.minor plus the workflow run number (always numeric semver so
//   macOS DMG names, Windows NSIS version resources and upgrade comparisons work).
//
// Prints GitHub Actions outputs (`key=value`) to stdout or GITHUB_OUTPUT.
import { appendFileSync, readFileSync } from "node:fs"

const pkg = JSON.parse(readFileSync("package.json", "utf8"))
const base = String(pkg.version || "")
const host = readFileSync("internal/host/server.go", "utf8")
if (host.match(/^const Version = "([^"]+)"$/m)?.[1] !== base) {
  console.error(`Go host version does not match package.json version ${base}`)
  process.exit(1)
}
const baseMatch = /^(\d+)\.(\d+)\.(\d+)$/.exec(base)
if (!baseMatch) {
  console.error(`package.json version must be X.Y.Z, got ${JSON.stringify(base)}`)
  process.exit(1)
}

const refType = process.env.GITHUB_REF_TYPE || ""
const refName = process.env.GITHUB_REF_NAME || ""
const runNumber = process.env.GITHUB_RUN_NUMBER || ""

let version
let tag
let prerelease
let title

if (refType === "tag") {
  if (!/^v\d+\.\d+\.\d+$/.test(refName)) {
    console.error(`release tag must look like vX.Y.Z, got ${JSON.stringify(refName)}`)
    process.exit(1)
  }
  version = refName.slice(1)
  if (version !== base) {
    console.error(`tag ${refName} does not match package.json version ${base}`)
    process.exit(1)
  }
  tag = refName
  prerelease = "false"
  title = `redcat ${tag} · 小红猫`
} else {
  if (!/^\d+$/.test(runNumber)) {
    console.error("GITHUB_RUN_NUMBER is required for preview releases")
    process.exit(1)
  }
  // Keep installer version numeric (X.Y.Z) for DMG/NSIS compatibility while using
  // a standard SemVer prerelease tag so previews never outnumber stable patch tags.
  version = base
  tag = `v${base}-preview.${runNumber}`
  prerelease = "true"
  title = `redcat ${tag} · 小红猫`
}

const outputs = [
  `version=${version}`,
  `tag=${tag}`,
  `prerelease=${prerelease}`,
  `release_title=${title}`,
]
const text = outputs.join("\n") + "\n"
if (process.env.GITHUB_OUTPUT) appendFileSync(process.env.GITHUB_OUTPUT, text)
else process.stdout.write(text)
