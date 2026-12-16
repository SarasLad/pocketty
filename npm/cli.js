#!/usr/bin/env node
const { spawnSync } = require("child_process");
const fs = require("fs");
const path = require("path");

const os = { win32: "windows", darwin: "darwin", linux: "linux", android: "linux" }[process.platform];
const arch = { x64: "amd64", arm64: "arm64" }[process.arch];
const bin = path.join(__dirname, "dist", `pocketty-${os}-${arch}${os === "windows" ? ".exe" : ""}`);

if (!os || !arch || !fs.existsSync(bin)) {
  console.error(`pocketty doesn't support ${process.platform}/${process.arch} yet`);
  process.exit(1);
}
// Publishing from Windows can drop the executable bit.
try { fs.chmodSync(bin, 0o755); } catch {}

const res = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });
if (res.error) console.error(res.error.message);
process.exit(res.status ?? 1);