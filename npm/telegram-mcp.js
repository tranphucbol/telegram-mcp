#!/usr/bin/env node
const { spawn } = require("node:child_process")

const platform = `${process.platform}-${process.arch}`
const file = process.platform === "win32" ? "telegram-mcp.exe" : "telegram-mcp"

let binary
try {
  binary = require.resolve(`@tranphucbol/telegram-mcp-${platform}/${file}`)
} catch {
  console.error(
    `telegram-mcp: no binary for ${platform}. Either this platform is not supported, ` +
      "or the install skipped optional dependencies.",
  )
  process.exit(1)
}

const child = spawn(binary, process.argv.slice(2), { stdio: "inherit" })

for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"]) process.on(signal, () => child.kill(signal))

child.on("error", (error) => {
  console.error(`telegram-mcp: ${error.message}`)
  process.exit(1)
})
child.on("exit", (code, signal) => {
  if (!signal) process.exit(code ?? 1)
  process.removeAllListeners(signal)
  process.kill(process.pid, signal)
})
