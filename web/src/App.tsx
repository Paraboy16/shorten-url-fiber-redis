import { type FormEvent, useCallback, useEffect, useState } from "react";
import { ApiError, type CreatedLink, createLink, getStats } from "./api";
import { CopyButton } from "./CopyButton";
import { addLink, loadLinks, type SavedLink, saveLinks } from "./history";

const EXPIRY_OPTIONS = [
  { hours: 1, label: "1 hour" },
  { hours: 24, label: "1 day" },
  { hours: 24 * 7, label: "7 days" },
  { hours: 24 * 30, label: "30 days" },
  { hours: 24 * 365, label: "1 year" },
];

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

const withoutScheme = (url: string) => url.replace(/^https?:\/\//, "");

export function App() {
  const [url, setUrl] = useState("");
  const [alias, setAlias] = useState("");
  const [expiry, setExpiry] = useState(24);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [created, setCreated] = useState<CreatedLink | null>(null);
  const [links, setLinks] = useState(loadLinks);

  useEffect(() => saveLinks(links), [links]);

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const link = await createLink({ url, short: alias.trim(), expiry });
      setCreated(link);
      setLinks((current) =>
        addLink(current, {
          short: link.short,
          shortUrl: link.short_url,
          url: link.url,
          expiresAt: link.expires_at,
          clicks: 0,
        }),
      );
      setUrl("");
      setAlias("");
    } catch (err) {
      setCreated(null);
      setError(err instanceof ApiError ? err.message : "Something went wrong. Try again.");
    } finally {
      setBusy(false);
    }
  }

  // Updates click counts and drops links that have expired on the server.
  const refresh = useCallback(async () => {
    const results = await Promise.all(
      loadLinks().map(async ({ short }) => {
        try {
          return { short, clicks: (await getStats(short)).clicks };
        } catch (err) {
          return { short, gone: err instanceof ApiError && err.status === 404 };
        }
      }),
    );
    const byShort = new Map(results.map((result) => [result.short, result]));
    setLinks((current) =>
      current
        .filter((link) => !byShort.get(link.short)?.gone)
        .map((link) => ({ ...link, clicks: byShort.get(link.short)?.clicks ?? link.clicks })),
    );
  }, []);

  useEffect(() => {
    void refresh();
    window.addEventListener("focus", refresh);
    return () => window.removeEventListener("focus", refresh);
  }, [refresh]);

  return (
    <main>
      <p className="brand">
        <img src="/favicon.svg" alt="" width="28" height="28" />
        Shortcut
      </p>

      <h1>Take the short way.</h1>
      <p className="lede">Paste a long URL and get a short link you can name, time-limit and track.</p>

      <form onSubmit={handleSubmit}>
        <label className="field">
          <span>Long URL</span>
          <input
            type="text"
            inputMode="url"
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            placeholder="https://example.com/a/very/long/path"
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            required
          />
        </label>

        <div className="options">
          <label className="field">
            <span>
              Alias <small>optional</small>
            </span>
            <input
              type="text"
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              placeholder="my-link"
              pattern="[A-Za-z0-9_\-]{3,32}"
              title="3 to 32 letters, numbers, - or _"
              value={alias}
              onChange={(event) => setAlias(event.target.value)}
            />
          </label>

          <label className="field">
            <span>Expires after</span>
            <select value={expiry} onChange={(event) => setExpiry(Number(event.target.value))}>
              {EXPIRY_OPTIONS.map((option) => (
                <option key={option.hours} value={option.hours}>
                  {option.label}
                </option>
              ))}
            </select>
          </label>

          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Shortening…" : "Shorten"}
          </button>
        </div>
      </form>

      <div aria-live="polite">
        {error && <p className="error">{error}</p>}
        {created && <Sign link={created} />}
      </div>

      <LinkList links={links} onRemove={(short) => setLinks((all) => all.filter((link) => link.short !== short))} />
    </main>
  );
}

function Sign({ link }: { link: CreatedLink }) {
  return (
    <section className="sign" aria-label="Your new short link">
      <div className="sign-row">
        <a href={link.short_url} target="_blank" rel="noreferrer">
          {withoutScheme(link.short_url)}
        </a>
        <CopyButton text={link.short_url} />
      </div>
      <p>
        Works until {dateFormat.format(new Date(link.expires_at))}. You can create {link.rate_limit} more in the next{" "}
        {link.rate_limit_reset} min.
      </p>
    </section>
  );
}

function LinkList({ links, onRemove }: { links: SavedLink[]; onRemove: (short: string) => void }) {
  return (
    <section className="links">
      <h2>Your links</h2>
      {links.length === 0 ? (
        <p className="empty">Links you create in this browser show up here with their click counts.</p>
      ) : (
        <ul>
          {links.map((link) => (
            <li key={link.short}>
              <div className="link-text">
                <a href={link.shortUrl} target="_blank" rel="noreferrer">
                  {withoutScheme(link.shortUrl)}
                </a>
                <span className="destination" title={link.url}>
                  {withoutScheme(link.url)}
                </span>
                <span className="expires">Expires {dateFormat.format(new Date(link.expiresAt))}</span>
              </div>
              <p className="clicks">
                <strong>{link.clicks}</strong> {link.clicks === 1 ? "click" : "clicks"}
              </p>
              <div className="actions">
                <CopyButton text={link.shortUrl} />
                <button
                  type="button"
                  className="hide"
                  onClick={() => onRemove(link.short)}
                  aria-label={`Hide ${link.short} from this list`}
                  title="Hides it here. The link keeps working until it expires."
                >
                  Hide
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
