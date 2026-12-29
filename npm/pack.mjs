// Lays out the npm packages: one per platform holding the binary, and the main one that picks it.
//   node npm/pack.mjs <version> <out>     from GoReleaser's dist/
//   node npm/pack.mjs --placeholder <out> empty packages, to reserve the names (see bootstrap.sh)
// Prints the package directories in publish order: the main package comes last, so it never
// points at a platform package that is not on npm yet.
import { chmodSync, copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"

const NAME = "@tranphucbol/telegram-mcp"
const REPOSITORY = "https://github.com/tranphucbol/telegram-mcp"
const PLATFORMS = [
  { goos: "darwin", goarch: "arm64", os: "darwin", cpu: "arm64" },
  { goos: "darwin", goarch: "amd64", os: "darwin", cpu: "x64" },
  { goos: "linux", goarch: "arm64", os: "linux", cpu: "arm64" },
  { goos: "linux", goarch: "amd64", os: "linux", cpu: "x64" },
  { goos: "windows", goarch: "arm64", os: "win32", cpu: "arm64" },
  { goos: "windows", goarch: "amd64", os: "win32", cpu: "x64" },
]

const root = dirname(dirname(fileURLToPath(import.meta.url)))
const [first, out] = process.argv.slice(2)
if (!first || !out) {
  console.error("usage: node npm/pack.mjs <version>|--placeholder <out>")
  process.exit(1)
}
const placeholder = first === "--placeholder"
const version = placeholder ? "0.0.0-placeholder" : first

const common = {
  version,
  license: "MIT",
  homepage: `${REPOSITORY}#readme`,
  // npm checks this against the repository that publishes.
  repository: { type: "git", url: `git+${REPOSITORY}.git` },
}

function write(dir, manifest) {
  const path = join(out, dir)
  mkdirSync(path, { recursive: true })
  writeFileSync(join(path, "package.json"), JSON.stringify(manifest, null, 2) + "\n")
  copyFileSync(join(root, "LICENSE"), join(path, "LICENSE"))
  return path
}

rmSync(out, { recursive: true, force: true })
const order = []

const binaries = placeholder
  ? []
  : JSON.parse(readFileSync(join(root, "dist/artifacts.json"), "utf8")).filter((a) => a.type === "Binary")

for (const { goos, goarch, os, cpu } of PLATFORMS) {
  const name = `${NAME}-${os}-${cpu}`
  const path = write(`${os}-${cpu}`, {
    name,
    ...common,
    description: `The ${os} ${cpu} binary of ${NAME}`,
    os: [os],
    cpu: [cpu],
  })
  writeFileSync(join(path, "README.md"), `The ${os} ${cpu} binary of ${NAME}. Install that package instead.\n`)
  if (!placeholder) {
    const binary = binaries.find((a) => a.goos === goos && a.goarch === goarch)
    if (!binary) throw new Error(`dist/ has no binary for ${goos}/${goarch}`)
    const target = join(path, os === "win32" ? "telegram-mcp.exe" : "telegram-mcp")
    copyFileSync(join(root, binary.path), target)
    chmodSync(target, 0o755)
  }
  order.push({ name, path })
}

const main = write("main", {
  name: NAME,
  ...common,
  description: "Telegram MCP server: read dialogs and messages, save drafts and send files",
  keywords: ["mcp", "telegram", "model-context-protocol"],
  ...(placeholder
    ? {}
    : {
        bin: { "telegram-mcp": "telegram-mcp.js" },
        engines: { node: ">=18" },
        optionalDependencies: Object.fromEntries(order.map(({ name }) => [name, version])),
      }),
})
if (placeholder) {
  writeFileSync(join(main, "README.md"), `Reserved for ${REPOSITORY}. The first release follows.\n`)
} else {
  copyFileSync(join(root, "README.md"), join(main, "README.md"))
  copyFileSync(join(root, "npm/telegram-mcp.js"), join(main, "telegram-mcp.js"))
  chmodSync(join(main, "telegram-mcp.js"), 0o755)
}
order.push({ name: NAME, path: main })

for (const { path } of order) console.log(path)
