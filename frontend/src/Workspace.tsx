import { useEffect, useState, useRef } from "react";
import { NavLink, useLocation, Navigate } from "react-router-dom";
import {
  LayoutDashboard,
  FolderOpen,
  CloudUpload,
  UserRound,
  LogOut,
  Download,
  HardDrive,
  Link2,
  Files,
  Search,
  FileText,
  Trash2,
  Copy,
  X,
  Image,
  FileArchive,
  Check,
} from "lucide-react";
import { Brand } from "./main";
import { api, date, size, download, error, Item, User, Share } from "./api";
const pages = [
  ["/dashboard", "Dashboard", LayoutDashboard],
  ["/files", "My files", FolderOpen],
  ["/upload", "Upload file", CloudUpload],
  ["/profile", "Profile", UserRound],
] as const;
const types = ["PDF", "PNG", "JPG", "JPEG", "TXT", "DOCX", "ZIP"];
function Dialog({
  file,
  remove,
  close,
  refresh,
}: {
  file: Item;
  remove: boolean;
  close: () => void;
  refresh: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [hours, set] = useState(24),
    [link, change] = useState(file.link),
    [busy, wait] = useState(false),
    [msg, fail] = useState(""),
    [copied, copy] = useState(false);
  const path = "/files/" + file.id;
  const url = location.origin + "/share/" + link?.token;
  useEffect(() => dialog.current?.showModal(), []);
  async function submit(revoke = false) {
    wait(true);
    fail("");
    copy(false);
    try {
      if (remove || revoke) {
        await api.delete(path + (remove ? "" : "/share"));
        close();
      } else {
        change((await api.post<Share>(path + "/share", { hours })).data);
      }
      refresh();
    } catch (e) {
      fail(error(e));
    } finally {
      wait(false);
    }
  }
  return (
    <dialog ref={dialog} className="card" onCancel={close}>
      <div className="stack">
        <div className="row">
          <h2>{remove ? "Delete file?" : "Share file"}</h2>
          <button className="icon" aria-label="Close" onClick={close}>
            <X />
          </button>
        </div>
        <strong className="break-all">{file.original_name}</strong>
        {remove ? (
          <p>This permanently deletes the file and its sharing link.</p>
        ) : (
          <>
            {link && (
              <>
                <div className="flex gap-2">
                  <input
                    readOnly
                    value={url}
                    aria-label="Public link"
                    onFocus={(e) => e.target.select()}
                  />
                  <button
                    aria-label="Copy link"
                    onClick={async () => {
                      try {
                        await navigator.clipboard.writeText(url);
                        copy(true);
                      } catch {
                        fail("Select the link and copy it manually.");
                      }
                    }}
                  >
                    {copied ? <Check /> : <Copy />}
                  </button>
                </div>
                <p>
                  Expires {new Date(link.expires_at).toLocaleString()}.
                  Generating another link disables this one.
                </p>
              </>
            )}
            <label>
              New link expires in
              <select value={hours} onChange={(e) => set(+e.target.value)}>
                <option value={1}>1 hour</option>
                <option value={24}>24 hours</option>
                <option value={168}>7 days</option>
              </select>
            </label>
          </>
        )}
        {msg && <p role="alert">{msg}</p>}
        <div className="flex gap-3 justify-end">
          <button
            className="secondary"
            disabled={busy}
            onClick={() => (link && !remove ? submit(true) : close())}
          >
            {link && !remove ? "Revoke" : "Cancel"}
          </button>
          <button
            disabled={busy}
            className={remove ? "danger" : ""}
            onClick={() => submit()}
          >
            {remove ? "Delete file" : link ? "Regenerate" : "Generate link"}
          </button>
        </div>
      </div>
    </dialog>
  );
}
export default function Workspace({
  user,
  logout,
}: {
  user: User;
  logout: () => void;
}) {
  const path = useLocation().pathname;
  const page = pages.find((p) => p[0] === path);
  const [stats, setStats] = useState<{
    files: number;
    storage: number;
    links: number;
    downloads: number;
  }>();
  const [items, list] = useState<Item[]>([]),
    [q, search] = useState(""),
    [type, filter] = useState("");
  const [version, set] = useState(0),
    [msg, fail] = useState(""),
    [progress, track] = useState<number | null>(null),
    [drag, hover] = useState(false),
    [success, notify] = useState("");
  const [modal, open] = useState<{ file: Item; remove: boolean }>(),
    [limit, max] = useState<number>(),
    [loading, load] = useState(true);
  const [profile, update] = useState(user);
  const refresh = () => set((v) => v + 1);
  const dashboard = path === "/dashboard";
  useEffect(() => {
    api
      .get("/health")
      .then((r) => max(r.data.max_bytes))
      .catch((e) => fail(error(e)));
    api
      .get("/auth/profile")
      .then((r) => update(r.data))
      .catch((e) => fail(error(e)));
  }, []);
  useEffect(() => {
    api
      .get("/dashboard/stats")
      .then((r) => setStats(r.data))
      .catch((e) => fail(error(e)));
  }, [version, path]);
  useEffect(() => {
    let active = true;
    load(true);
    const timer = setTimeout(
      () =>
        api
          .get("/files", { params: { q, type } })
          .then((r) => {
            if (active) list(r.data);
          })
          .catch((e) => {
            if (active) fail(error(e));
          })
          .finally(() => {
            if (active) load(false);
          }),
      150,
    );
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [q, type, version, path]);
  async function upload(f?: File) {
    if (!f || progress !== null) return;
    fail("");
    notify("");
    if (limit && f.size > limit) {
      fail("Maximum size is " + size(limit));
      return;
    }
    const body = new FormData();
    body.append("file", f);
    track(0);
    try {
      await api.post("/files/upload", body, {
        onUploadProgress: (e) => track(Math.round((e.progress ?? 0) * 100)),
      });
      notify(f.name + " uploaded");
      search("");
      filter("");
      refresh();
    } catch (e) {
      fail(error(e));
    } finally {
      track(null);
    }
  }
  if (!page) return <Navigate to="/dashboard" />;
  return (
    <div className="shell">
      <aside>
        <Brand />
        <nav>
          {pages.map(([href, label, Icon]) => (
            <NavLink
              key={href}
              to={href}
              onClick={() => {
                fail("");
                notify("");
              }}
            >
              <Icon />
              {label}
            </NavLink>
          ))}
        </nav>
        <button className="logout" onClick={logout}>
          <LogOut />
          Sign out
        </button>
      </aside>
      <main className="content">
        <header>
          <div>
            <h2>{page[1]}</h2>
            <p>
              {dashboard
                ? "Welcome back, " + user.name + "."
                : path === "/profile"
                  ? "Your account details"
                  : "Manage your personal vault"}
            </p>
          </div>
          <NavLink className="avatar" to="/profile">
            {user.name[0].toUpperCase()}
          </NavLink>
        </header>
        {msg && (
          <button role="alert" onClick={() => fail("")}>
            {msg}
            <X />
          </button>
        )}
        {success && (
          <button className="notice" onClick={() => notify("")}>
            {success}
            <X />
          </button>
        )}
        {dashboard && (
          <div className="stats">
            {(
              [
                [Files, "Total files", stats?.files],
                [HardDrive, "Storage used", stats && size(stats.storage)],
                [Link2, "Active links", stats?.links],
                [Download, "Downloads", stats?.downloads],
              ] as const
            ).map(([Icon, label, value]) => (
              <div key={label} className="card">
                <Icon className="big" />
                <div>
                  <p>{label}</p>
                  <strong>{value ?? "…"}</strong>
                </div>
              </div>
            ))}
          </div>
        )}
        {(dashboard || path === "/upload") && (
          <label
            className={"drop " + (drag ? "drag" : "")}
            onDragOver={(e) => {
              e.preventDefault();
              hover(true);
            }}
            onDragLeave={() => hover(false)}
            onDrop={(e) => {
              e.preventDefault();
              hover(false);
              if (e.dataTransfer.files.length !== 1) {
                fail("Choose one file at a time");
                return;
              }
              upload(e.dataTransfer.files[0]);
            }}
          >
            <CloudUpload className="big" />
            <strong>Drag and drop a file here</strong>
            <p>
              PDF, PNG, JPG, TXT, DOCX or ZIP{" "}
              {limit ? " · Up to " + size(limit) : ""}
            </p>
            <input
              type="file"
              className="sr-only"
              accept={types.map((t) => "." + t.toLowerCase()).join(",")}
              disabled={progress !== null}
              onChange={(e) => {
                upload(e.target.files?.[0]);
                e.target.value = "";
              }}
            />
            {progress === null ? (
              <span className="btn">Browse files</span>
            ) : (
              <>
                <progress value={progress} max={100} />
                {progress}%
              </>
            )}
          </label>
        )}
        {path === "/profile" && (
          <section className="card stack break-all">
            <h2>{profile.name}</h2>
            <p>{profile.email}</p>
            <p>Member since {date(profile.created_at)}</p>
          </section>
        )}
        {(dashboard || path === "/files") && (
          <section className="card tablebox">
            <div className="row flex-wrap">
              <h3>My files</h3>
              <div className="flex gap-2">
                <label className="search">
                  <Search />
                  <input
                    type="search"
                    value={q}
                    placeholder="Search files"
                    onChange={(e) => search(e.target.value)}
                  />
                </label>
                <select
                  aria-label="File type"
                  value={type}
                  onChange={(e) => filter(e.target.value)}
                >
                  <option value="">All types</option>
                  {types.map((t) => (
                    <option key={t}>{t}</option>
                  ))}
                </select>
              </div>
            </div>
            <div className="overflow-x-auto">
              <table>
                <thead>
                  <tr>
                    {[
                      "File name",
                      "Size",
                      "Uploaded",
                      "Downloads",
                      "Actions",
                    ].map((x) => (
                      <th key={x}>{x}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {items.map((f) => {
                    const ext = f.original_name.split(".").pop()?.toUpperCase();
                    const Icon =
                      ext === "ZIP"
                        ? FileArchive
                        : types.slice(1, 4).includes(ext || "")
                          ? Image
                          : FileText;
                    return (
                      <tr key={f.id}>
                        <td>
                          <div className="flex items-center gap-3">
                            <Icon
                              className={
                                ext === "PDF" ? "text-red-500" : "text-blue-600"
                              }
                            />
                            <span
                              className="truncate max-w-60"
                              title={f.original_name}
                            >
                              {f.original_name}
                            </span>
                          </div>
                        </td>
                        <td>{size(f.size)}</td>
                        <td>{date(f.created_at)}</td>
                        <td>{f.download_count}</td>
                        <td>
                          <button
                            title="Download"
                            className="icon"
                            onClick={async () => {
                              try {
                                await download(
                                  "/files/" + f.id,
                                  f.original_name,
                                );
                                refresh();
                              } catch (e) {
                                fail(error(e));
                              }
                            }}
                          >
                            <Download />
                          </button>
                          <button
                            title="Share"
                            className={"icon " + (f.link ? "active" : "")}
                            onClick={() => open({ file: f, remove: false })}
                          >
                            <Link2 />
                          </button>
                          <button
                            title="Delete"
                            className="icon"
                            onClick={() => open({ file: f, remove: true })}
                          >
                            <Trash2 />
                          </button>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
            {(loading || !items.length) && (
              <p className="p-8 text-center">
                {loading
                  ? "Loading…"
                  : q || type
                    ? "No matching files"
                    : "Your uploaded files will appear here."}
              </p>
            )}
          </section>
        )}
        {modal && (
          <Dialog {...modal} close={() => open(undefined)} refresh={refresh} />
        )}
      </main>
    </div>
  );
}
