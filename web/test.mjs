import { test } from "node:test";
import { strict as assert } from "node:assert";
import { readFile } from "node:fs/promises";
import { chromium } from "playwright";
test("MCP dashboard works in an embedded host", async (t) => {
  const browser = await chromium.launch({ args: ["--no-sandbox"] });
  t.after(() => browser.close());
  const page = await browser.newPage({ viewport: { width: 710, height: 780 } });
  page.setDefaultTimeout(4000);
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  page.on("console", (msg) => {
    if (msg.type() === "error") console.log(msg.text().slice(0, 350));
  });
  await page.setContent(
    '<body style="margin:0"><iframe style="width:100%;height:100vh;border:0"></iframe></body>',
  );
  await page.evaluate(
    (html) => {
      const data = {
        initialized: true,
        entries: [{ name: "npm personal", provider: "npm" }],
        sources: [
          { name: "GitHub CLI", provider: "GitHub", source: "gh" },
          { name: "npm registry", provider: "npm", source: "npm" },
          { name: "Vercel CLI", provider: "Vercel", source: "vercel" },
          { name: "Docker Hub", provider: "Docker", source: "docker" },
          { name: "registry.test", provider: "Docker", source: "docker" },
          { name: "registry.example", provider: "Docker", source: "docker" },
        ],
      };
      const result = () => ({
        content: [{ type: "text", text: JSON.stringify(data) }],
        structuredContent: data,
      });
      window.calls = [];
      window.onmessage = ({ data: msg, source }) => {
        const send = (body) =>
          source.postMessage({ jsonrpc: "2.0", ...body }, "*");
        const reply = (result) => send({ id: msg.id, result });
        if (msg.method === "ui/initialize")
          reply({
            protocolVersion: "2026-01-26",
            hostInfo: { name: "t3-code", version: "1.0.0" },
            hostCapabilities: { serverTools: {} },
            hostContext: { theme: "dark", displayMode: "inline" },
          });
        if (msg.method === "ui/notifications/initialized") {
          send({
            method: "ui/notifications/tool-input",
            params: { arguments: {} },
          });
          send({ method: "ui/notifications/tool-result", params: result() });
        }
        if (msg.method === "tools/call") {
          window.calls.push(msg.params);
          const a = msg.params.arguments;
          if (a.operation === "add")
            data.entries.push({ name: a.name, provider: a.provider });
          if (a.operation === "delete")
            data.entries = data.entries.filter((e) => e.name !== a.name);
          reply(result());
        }
      };
      document.querySelector("iframe").srcdoc = html;
    },
    await readFile("dist/dashboard.html", "utf8"),
  );
  const ui = page.frameLocator("iframe");
  const button = (name) => ui.getByRole("button", { name });
  await ui.getByText("GitHub CLI", { exact: true }).waitFor();
  for (const width of [710, 350]) {
    await page.setViewportSize({ width, height: 780 });
    assert.equal(
      await ui
        .locator("body")
        .evaluate((el) => el.scrollWidth <= el.clientWidth),
      true,
    );
    if (process.env.KEYRING_TEST_SHOTS)
      await ui
        .locator("main")
        .screenshot({
          path: process.env.KEYRING_TEST_SHOTS + "/" + width + ".png",
        });
  }
  await ui.getByRole("searchbox").fill("Vercel");
  assert.equal(await ui.locator(".row").count(), 1);
  await button("Add key").click();
  await ui.getByLabel("Key name").fill("GitHub test");
  await ui.getByLabel("Provider").fill("GitHub");
  await button("Continue on desktop").click();
  await button("GitHub test").click();
  await button("Delete").click();
  await button("Remove from vault").click();
  await button("Refresh").click();
  await page.waitForFunction(() => window.calls.length === 3);
  assert.deepEqual(await page.evaluate(() => window.calls[0].arguments), {
    operation: "add",
    name: "GitHub test",
    provider: "GitHub",
    expires: "",
  });
  assert.deepEqual(errors, []);
});
