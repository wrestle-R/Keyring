import { build } from "esbuild";
import { mkdir, writeFile } from "node:fs/promises";
const result = await build({
  entryPoints: ["dashboard.jsx"],
  bundle: true,
  minify: true,
  write: false,
  outdir: "../Go-cli/internal/keyring/dist",
  loader: { ".woff2": "dataurl" },
  define: { "process.env.NODE_ENV": '"production"' },
});
const bundle = (ext) =>
  result.outputFiles.find((f) => f.path.endsWith(ext)).text;
await mkdir("../Go-cli/internal/keyring/dist", { recursive: true });
await writeFile(
  "../Go-cli/internal/keyring/dist/dashboard.html",
  `<!doctype html><html lang="en"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Keyring</title><style>${bundle(".css")}</style></head>
<body><div id="root"></div><script>${bundle(".js").replaceAll(/<\/script/gi, "<\\/script")}</script></body></html>`,
);
