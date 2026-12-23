#!/usr/bin/env node
const { spawnSync } = require("node:child_process");
const { resolve } = require("node:path");
const result = spawnSync(
  resolve(__dirname, "../bin/keyring"),
  process.argv.slice(2),
  { stdio: "inherit" },
);
if (result.error)
  console.error("Build Keyring with npm run build in Go-cli first.");
process.exitCode = result.status ?? 1;
