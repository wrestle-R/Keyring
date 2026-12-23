const { execFileSync } = require("node:child_process");
const { mkdirSync } = require("node:fs");
const { resolve } = require("node:path");
process.chdir(resolve(__dirname, ".."));
execFileSync("node", ["build.mjs"], { cwd: "../Dashboard", stdio: "inherit" });
mkdirSync("bin", { recursive: true });
execFileSync(
  "go",
  ["build", "-trimpath", "-o", "bin/keyring", "./cmd/keyring"],
  { stdio: "inherit" },
);
