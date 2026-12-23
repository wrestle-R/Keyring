import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { App } from "@modelcontextprotocol/ext-apps";
import {
  siExpo,
  siGithub,
  siVercel,
  siDocker,
  siNpm,
  siCloudflare,
  siRailway,
  siGitlab,
} from "simple-icons";
import {
  KeyRound,
  LockKeyhole,
  ArrowLeft,
  Plus,
  ChevronRight,
  RotateCw,
  Search,
  Link2,
  Check,
  ShieldCheck,
  Eye,
  Trash2,
  Pencil,
  RefreshCcw,
  Import,
  X,
  LoaderCircle,
} from "lucide-react";
import "./style.css";

const app = new App(
  { name: "Keyring", version: "0.1.0" },
  { availableDisplayModes: ["inline", "fullscreen"] },
);
const icons = {
  expo: siExpo,
  github: siGithub,
  vercel: siVercel,
  docker: siDocker,
  npm: siNpm,
  cloudflare: siCloudflare,
  railway: siRailway,
  gitlab: siGitlab,
};
const sources = {
  expo: "Expo manages this session. Run eas whoami locally to check the current account.",
  gh: "GitHub CLI manages this sign-in. Use gh for authenticated GitHub operations. Run gh auth status locally to check your account.",
  npm: "A registry token is configured in your user .npmrc. Importing saves an independent encrypted copy. Changes in npm will not update the copy.",
  vercel:
    "Vercel CLI manages this session and refreshes it. Run vercel whoami locally to check the current account.",
  docker:
    "Docker lists this registry in its configuration. Docker manages the sign-in. A registry entry may remain after the session expires.",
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
    : "Never";
}
function status(e) {
  if (e.source) return "Linked";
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
  if (!Array.isArray(data.entries) || !Array.isArray(data.sources))
    throw Error("Refresh to reconnect to Keyring.");
  return data;
}
function Keyring() {
  const [view, setView] = useState(null),
    [tab, setTab] = useState("All"),
    [search, setSearch] = useState("");
  const [panel, setPanel] = useState("list"),
    [entry, select] = useState(null);
  const [busy, wait] = useState(""),
    [error, fail] = useState(""),
    [notice, notify] = useState("");
  useEffect(() => {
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
        setTab(args.operation === "delete" ? "All" : "Vault");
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
  const vault = view?.entries || [],
    links = view?.sources || [];
  const tabs = { All: [...vault, ...links], Vault: vault, Linked: links };
  const rows = tabs[tab].filter((e) =>
    (e.name + " " + e.provider + " " + status(e))
      .toLowerCase()
      .includes(search.trim().toLowerCase()),
  );
  const back = () =>
    go(
      panel === "list" || panel === "details" || panel === "add"
        ? "list"
        : "details",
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
        {view && panel === "list" && (
          <>
            <button
              className="icon"
              aria-label="Refresh"
              title="Refresh"
              disabled={!!busy}
              onClick={() => run()}
            >
              <RotateCw />
            </button>
            <button
              className="primary"
              disabled={!!busy}
              onClick={() => go("add", null)}
            >
              <Plus />
              Add key
            </button>
          </>
        )}
        {panel !== "list" && (
          <button
            className="icon"
            disabled={!!busy}
            aria-label="Close"
            onClick={() => go("list")}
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
              <nav>
                {Object.entries(tabs).map(([t, list]) => (
                  <button
                    key={t}
                    aria-pressed={t === tab}
                    onClick={() => setTab(t)}
                  >
                    {t}
                    <span>{list.length}</span>
                  </button>
                ))}
                <label className="search">
                  <Search />
                  <input
                    type="search"
                    aria-label="Search keys"
                    placeholder="Search keys"
                    value={search}
                    onChange={(ev) => setSearch(ev.target.value)}
                  />
                </label>
              </nav>
              {rows.length ? (
                <section className="rows">
                  {rows.map((e, i) => (
                    <button
                      className="row"
                      key={i}
                      onClick={() => go("details", e)}
                    >
                      <Logo provider={e.provider} />
                      <div className="identity">
                        <strong>{e.name}</strong>
                        <small>{e.provider}</small>
                      </div>
                      <span className="expires">
                        {e.source
                          ? "Managed by CLI"
                          : e.expires
                            ? "Expires " + date(e.expires)
                            : "No expiry set"}
                      </span>
                      <span className={"status " + status(e)}>
                        {e.source ? <Link2 /> : <i />}
                        {status(e)}
                      </span>
                      <ChevronRight className="chevron" />
                    </button>
                  ))}
                </section>
              ) : (
                <div className="empty">
                  <KeyRound />
                  <strong>{search ? "No matches" : "No keys here yet"}</strong>
                  <p>
                    {search
                      ? "Try a different name or provider."
                      : tab === "Linked"
                        ? "Supported CLI accounts will appear here."
                        : "Add a key to store it in your local vault."}
                  </p>
                </div>
              )}
              <footer>
                <LockKeyhole />
                {view.initialized
                  ? "Vault locked · Local storage"
                  : "Local vault not set up"}
                {!view.initialized && (
                  <button onClick={() => run({ operation: "setup" })}>
                    Set up vault
                  </button>
                )}
              </footer>
            </>
          ) : (
            <article>
              <button className="back" onClick={back}>
                <ArrowLeft />
                Back
              </button>
              {panel === "details" ? (
                <>
                  <div className="heading">
                    <Logo provider={entry.provider} />
                    <h2>{entry.name}</h2>
                  </div>
                  {entry.source ? (
                    <>
                      <p>{sources[entry.source]}</p>
                      {entry.source === "npm" && (
                        <button
                          className="primary"
                          onClick={() => go("import-npm")}
                        >
                          <Import />
                          Import to vault
                        </button>
                      )}
                    </>
                  ) : (
                    <>
                      <dl>
                        {[
                          ["Provider", entry.provider],
                          ["Status", status(entry)],
                          [
                            "Expires",
                            entry.expires
                              ? date(entry.expires)
                              : "No expiry set",
                          ],
                          ["Updated", date(entry.updated)],
                          ["Last checked", date(entry.checked)],
                        ].map(([k, v]) => (
                          <div key={k}>
                            <dt>{k}</dt>
                            <dd>{v}</dd>
                          </div>
                        ))}
                      </dl>
                      <div className="actions">
                        {["github", "npm"].includes(
                          entry.provider.toLowerCase(),
                        ) && (
                          <button
                            onClick={() =>
                              run({ operation: "check", name: entry.name })
                            }
                          >
                            <ShieldCheck />
                            Verify
                          </button>
                        )}
                        <button
                          onClick={() =>
                            run({ operation: "show", name: entry.name })
                          }
                        >
                          <Eye />
                          View on desktop
                        </button>
                        <button onClick={() => go("edit")}>
                          <Pencil />
                          Edit
                        </button>
                        <button
                          onClick={() =>
                            run({ operation: "replace", name: entry.name })
                          }
                        >
                          <RefreshCcw />
                          Replace token
                        </button>
                        <button className="danger" onClick={() => go("delete")}>
                          <Trash2 />
                          Delete
                        </button>
                      </div>
                    </>
                  )}
                </>
              ) : panel === "delete" ? (
                <>
                  <h2>Remove {entry.name}?</h2>
                  <p>
                    This removes your vault copy. The token will still work at
                    the provider.
                  </p>
                  <button
                    className="danger"
                    onClick={() =>
                      run({ operation: "delete", name: entry.name })
                    }
                  >
                    <Trash2 />
                    Remove from vault
                  </button>
                </>
              ) : (
                <form onSubmit={submit}>
                  <h2>
                    {
                      {
                        add: "Add key",
                        edit: "Edit details",
                        "import-npm": "Import npm token",
                      }[panel]
                    }
                  </h2>
                  <p>
                    {panel === "add"
                      ? "Enter the token in the next desktop prompt. Only use public labels here."
                      : panel === "edit"
                        ? "Labels and expiry dates are visible to your agent."
                        : "The original token stays in your user .npmrc."}
                  </p>
                  <label>
                    Key name
                    <input
                      autoFocus
                      name={panel === "edit" ? "rename" : "name"}
                      placeholder="GitHub personal"
                      maxLength={64}
                      required
                      defaultValue={
                        panel === "edit"
                          ? entry.name
                          : panel === "import-npm"
                            ? "npm personal"
                            : ""
                      }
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
                    Expires <span>(optional)</span>
                    <input
                      name="expires"
                      type="date"
                      defaultValue={entry?.expires}
                    />
                  </label>
                  <button className="primary">
                    <LockKeyhole />
                    Continue on desktop
                  </button>
                </form>
              )}
            </article>
          )}
        </fieldset>
      )}
    </main>
  );
}
createRoot(document.querySelector("#root")).render(<Keyring />);
