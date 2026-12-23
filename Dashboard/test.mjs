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
        entries: [
          {
            name: "Release automation",
            provider: "GitHub",
            account: "dev-example",
            verifiedAccount: "dev-example",
            tokenType: "PAT",
            issued: "2026-11-08",
            saved: "2026-11-09T10:00:00Z",
            status: "Verified",
            desktop: true,
          },
          {
            name: "Preview deployments",
            provider: "Vercel",
            account: "example-team",
            tokenType: "PAT",
            saved: "2026-10-20T10:00:00Z",
          },
          {
            name: "Repository maintenance",
            provider: "GitHub",
            account: "example-lab",
            tokenType: "PAT",
            saved: "2026-09-12T10:00:00Z",
            desktop: true,
          },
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
    await readFile("../Go-cli/internal/keyring/dist/dashboard.html", "utf8"),
  );
  const ui = page.frameLocator("iframe");
  const button = (name) => ui.getByRole("button", { name });
  await ui.getByText("Release automation", { exact: true }).waitFor();
  for (const width of [710, 350]) {
    await page.setViewportSize({ width, height: 780 });
    assert.equal(
      await ui
        .locator("body")
        .evaluate((el) => el.scrollWidth <= el.clientWidth),
      true,
    );
    if (process.env.KEYRING_TEST_SHOTS)
      await ui.locator("main").screenshot({
        path: process.env.KEYRING_TEST_SHOTS + "/" + width + ".png",
      });
  }
  assert.equal(await ui.locator("details,summary,[aria-expanded]").count(), 0);
  assert.equal(await ui.getByText(/Linked|Vault|Docker|↗|›/).count(), 0);
  assert.equal(await ui.getByText("PAT", { exact: true }).count(), 3);
  await ui.getByRole("searchbox").fill("example-team");
  assert.equal(await ui.locator(".row").count(), 1);
  await button("Add token").click();
  await ui.getByLabel("Token name").fill("GitHub test");
  await ui.getByLabel("Provider").fill("GitHub");
  assert.equal(await ui.getByLabel("Purpose").count(), 0);
  await ui.getByLabel("Token type").selectOption("API key");
  await button("Continue on desktop").click();
  await ui
    .locator(".row")
    .filter({ hasText: "GitHub test" })
    .getByRole("button", { name: "Delete" })
    .click();
  await button("Remove token").click();
  await button("Refresh").click();
  await page.waitForFunction(() => window.calls.length === 3);
  assert.deepEqual(await page.evaluate(() => window.calls[0].arguments), {
    operation: "add",
    name: "GitHub test",
    provider: "GitHub",
    expires: "",
    issued: "",
    account: "",
    tokenType: "API key",
  });
  assert.deepEqual(errors, []);
});
