import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { App } from "@modelcontextprotocol/ext-apps";
import {
  siExpo,
  siGithub,
  siVercel,
  siNpm,
  siCloudflare,
  siRailway,
  siGitlab,
} from "simple-icons";
import {
  KeyRound,
  LockKeyhole,
  Plus,
  RotateCw,
  Search,
  Check,
  ShieldCheck,
  Eye,
  Trash2,
  Pencil,
  RefreshCcw,
  X,
  LoaderCircle,
} from "lucide-react";
import "./style.css";

const snapshot = document.getElementById("inventory");
const app = snapshot
  ? null
  : new App(
      { name: "Keyring", version: "0.2.0" },
      { availableDisplayModes: ["inline", "fullscreen"] },
    );
const icons = {
  expo: siExpo,
  github: siGithub,
  vercel: siVercel,
  npm: siNpm,
  cloudflare: siCloudflare,
  railway: siRailway,
  gitlab: siGitlab,
};
function Logo({ provider }) {
  const key = provider.toLowerCase();
  const icon = Object.hasOwn(icons, key) ? icons[key] : undefined;
  return (
    <span
      className="provider"
      style={{
        color:
          icon &&
          !["github", "vercel", "railway"].includes(provider.toLowerCase())
            ? "#" + icon.hex
            : undefined,
      }}
    >
      {icon ? (
        <svg
          width="21"
          height="21"
          viewBox="0 0 24 24"
          fill="currentColor"
          aria-hidden
        >
          <path d={icon.path} />
        </svg>
      ) : (
        <KeyRound size={19} />
      )}
    </span>
  );
}
function date(d) {
  return d
    ? new Date(d.length === 10 ? d + "T12:00:00" : d).toLocaleDateString(
        "en-US",
        { day: "numeric", month: "short", year: "numeric" },
      )
    : "Unknown";
}
function status(e) {
  if (e.status === "Rejected") return "Rejected";
  if (e.expires) {
    const days = (Date.parse(e.expires + "T23:59:59") - Date.now()) / 86400000;
    if (days < 0) return "Expired";
    if (days < 14) return "Expiring";
  }
  return e.status || "Unchecked";
}
function read(result) {
  if (result.isError)
    throw Error(
      result.content?.[0]?.text || "Keyring could not complete that action.",
    );
  const data = result.structuredContent ?? JSON.parse(result.content[0].text);
  if (!Array.isArray(data.entries))
    throw Error("Refresh to reconnect to Keyring.");
  return data;
}
function Keyring() {
  const [view, setView] = useState(() =>
      snapshot ? JSON.parse(snapshot.textContent) : null,
    ),
    [search, setSearch] = useState("");
  const [panel, setPanel] = useState("list"),
    [entry, select] = useState(null);
  const [busy, wait] = useState(""),
    [error, fail] = useState(""),
    [notice, notify] = useState("");
  useEffect(() => {
    if (snapshot) return;
    const theme = (ctx) => {
      if (ctx?.theme) document.documentElement.dataset.theme = ctx.theme;
    };
    app.onhostcontextchanged = theme;
    app.ontoolresult = (r) => {
      try {
        setView(read(r));
      } catch (e) {
        fail(e.message);
      }
    };
    app
      .connect()
      .then(() => theme(app.getHostContext()))
      .catch(() => fail("Open Keyring in an active T3 Code session."));
  }, []);
  function go(next, e = entry) {
    select(e);
    setPanel(next);
    fail("");
    notify("");
  }
  async function run(args) {
    wait(
      args ? "Approve in the Keyring dialog on your desktop." : "Refreshing…",
    );
    fail("");
    notify("");
    try {
      const result = await app.callServerTool(
        {
          name: args ? "manage_credential" : "list_credentials",
          arguments: args || {},
        },
        { timeout: 185000 },
      );
      const data = read(result);
      setView(data);
      go("list", null);
      notify(data.message);
      if (args) {
        setSearch("");
      }
    } catch (e) {
      fail(e.message || "Reconnect to the agent session and try again.");
    } finally {
      wait("");
    }
  }
  function submit(ev) {
    ev.preventDefault();
    const data = Object.fromEntries(new FormData(ev.target));
    run({
      operation: panel,
      ...(panel === "edit" ? { name: entry.name } : {}),
      ...data,
    });
  }
  const rows = (view?.entries || []).filter((e) =>
    [e.name, e.provider, e.tokenType, e.verifiedAccount, e.account, status(e)]
      .join(" ")
      .toLowerCase()
      .includes(search.trim().toLowerCase()),
  );
  return (
    <main aria-busy={!!busy}>
      <header>
        <div className="brand">
          <span className="mark">
            <KeyRound size={23} strokeWidth={2.4} />
          </span>
          <h1>Keyring</h1>
        </div>
        {snapshot ? (
          <small>Read only</small>
        ) : panel === "list" ? (
          <>
            <button
              className="icon"
              aria-label="Refresh"
              disabled={!!busy}
              onClick={() => run()}
            >
              <RotateCw />
            </button>
            <button
              className="primary"
              disabled={!!busy || !view}
              onClick={() => go("add", null)}
            >
              <Plus />
              Add token
            </button>
          </>
        ) : (
          <button
            className="icon"
            onClick={() => go("list")}
            aria-label="Close"
            disabled={!!busy}
          >
            <X />
          </button>
        )}
      </header>
      {busy && (
        <div className="banner" role="status">
          <LoaderCircle className="spin" />
          {busy}
        </div>
      )}
      {error && (
        <div className="banner problem" role="alert">
          {error}
        </div>
      )}
      {notice && (
        <div className="banner" role="status">
          <Check />
          {notice}
        </div>
      )}
      {!view && !error && <p>Opening Keyring…</p>}
      {view && (
        <fieldset disabled={!!busy}>
          {panel === "list" ? (
            <>
              <div className="toolbar">
                <h2>
                  Tokens <span>{view.entries.length}</span>
                </h2>
                <label className="search">
                  <Search />
                  <input
                    type="search"
                    aria-label="Search tokens"
                    placeholder="Search tokens or accounts"
                    value={search}
                    onChange={(ev) => setSearch(ev.target.value)}
                  />
                </label>
              </div>
              {rows.map((e) => (
                <article className="row" key={e.name}>
                  <div className="lead">
                    <Logo provider={e.provider} />
                    <div className="id">
                      <div className="token-heading">
                        <strong>{e.name}</strong>
                        <span
                          className="type"
                          title={
                            e.tokenType === "PAT"
                              ? "Personal access token"
                              : undefined
                          }
                        >
                          {e.tokenType || "Unknown type"}
                        </span>
                      </div>
                      <div className="owner">
                        {e.provider} ·{" "}
                        {e.verifiedAccount || e.account ? (
                          <b>@{e.verifiedAccount || e.account}</b>
                        ) : (
                          "Account unknown"
                        )}
                        {e.account && !e.verifiedAccount && " (saved label)"}
                      </div>
                    </div>
                    <span className={"status " + status(e)}>{status(e)}</span>
                  </div>
                  {e.account &&
                    e.verifiedAccount &&
                    e.account !== e.verifiedAccount && (
                      <p className="problem">
                        Saved account @{e.account} differs from the verified
                        login.
                      </p>
                    )}
                  <div className="meta">
                    <span>
                      Saved <b>{date(e.saved)}</b>
                    </span>
                    <span>
                      Issued <b>{date(e.issued)}</b>
                    </span>
                    <span>
                      Expires <b>{date(e.expires)}</b>
                    </span>
                    {e.checked && (
                      <span>
                        Checked <b>{date(e.checked)}</b>
                      </span>
                    )}
                  </div>
                  {!snapshot && (
                    <div className="actions">
                      {["github", "npm"].includes(e.provider.toLowerCase()) && (
                        <button
                          onClick={() =>
                            run({ operation: "check", name: e.name })
                          }
                        >
                          <ShieldCheck />
                          Verify
                        </button>
                      )}
                      {!e.desktop && (
                        <>
                          <button
                            onClick={() =>
                              run({ operation: "show", name: e.name })
                            }
                          >
                            <Eye />
                            View on desktop
                          </button>
                          <button onClick={() => go("edit", e)}>
                            <Pencil />
                            Edit
                          </button>
                          <button
                            onClick={() =>
                              run({ operation: "replace", name: e.name })
                            }
                          >
                            <RefreshCcw />
                            Replace
                          </button>
                          <button
                            className="danger"
                            onClick={() => go("delete", e)}
                          >
                            <Trash2 />
                            Delete
                          </button>
                        </>
                      )}
                      {e.desktop && <small>Stored in desktop keyring</small>}
                    </div>
                  )}
                </article>
              ))}
              {!rows.length && (
                <div className="empty">
                  <KeyRound />
                  <strong>{search ? "No matches" : "No tokens yet"}</strong>
                  <p>
                    {search
                      ? "Try a provider, account, or token type."
                      : snapshot
                        ? "Open the Keyring MCP app to add a token."
                        : "Choose Add token to save your first token."}
                  </p>
                </div>
              )}
              {!snapshot && !view.initialized && (
                <button onClick={() => run({ operation: "setup" })}>
                  Set up local passphrase
                </button>
              )}
            </>
          ) : panel === "delete" ? (
            <section>
              <h2>Remove {entry.name}?</h2>
              <p>
                This removes your local copy. It does not revoke the provider
                token.
              </p>
              <button
                className="danger"
                onClick={() => run({ operation: "delete", name: entry.name })}
              >
                <Trash2 />
                Remove token
              </button>
            </section>
          ) : (
            <form onSubmit={submit}>
              <h2>{panel === "edit" ? "Edit token details" : "Add token"}</h2>
              <p>
                Only enter public details here. The desktop prompt handles
                secrets.
              </p>
              <label>
                Token name
                <input
                  autoFocus
                  name={panel === "edit" ? "rename" : "name"}
                  placeholder="Release automation"
                  maxLength={64}
                  required
                  defaultValue={entry?.name}
                />
              </label>
              {panel === "add" && (
                <label>
                  Provider
                  <input
                    name="provider"
                    list="providers"
                    maxLength={64}
                    required
                    placeholder="Choose or type a provider"
                  />
                  <datalist id="providers">
                    {Object.values(icons).map((x) => (
                      <option key={x.slug} value={x.title} />
                    ))}
                  </datalist>
                </label>
              )}
              <label>
                Account
                <input
                  name="account"
                  placeholder="Account handle"
                  defaultValue={entry?.account}
                  maxLength={64}
                />
              </label>
              <label>
                Token type
                <select name="tokenType" defaultValue={entry?.tokenType || ""}>
                  <option value="">Unspecified</option>
                  <option value="PAT">Personal access token (PAT)</option>
                  <option>API key</option>
                  <option>OAuth token</option>
                  <option>Other</option>
                </select>
              </label>
              <div className="dates">
                <label>
                  Issued
                  <input
                    name="issued"
                    type="date"
                    defaultValue={entry?.issued}
                  />
                </label>
                <label>
                  Expires
                  <input
                    name="expires"
                    type="date"
                    defaultValue={entry?.expires}
                  />
                </label>
              </div>
              <button className="primary">
                <LockKeyhole />
                Continue on desktop
              </button>
            </form>
          )}
        </fieldset>
      )}
    </main>
  );
}
createRoot(document.querySelector("#root")).render(<Keyring />);
