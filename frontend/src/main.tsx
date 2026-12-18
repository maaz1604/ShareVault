import { useState, useEffect } from "react";
import { createRoot } from "react-dom/client";
import {
  BrowserRouter,
  Routes,
  Route,
  Link,
  Navigate,
  useParams,
} from "react-router-dom";
import { useForm } from "react-hook-form";
import {
  Vault,
  ArrowRight,
  Download,
  FileText,
  Link2,
  ShieldCheck,
  Clock3,
} from "lucide-react";
import { api, User, error, download, size } from "./api";
import Workspace from "./Workspace";
import "./style.css";
export function Brand() {
  return (
    <Link className="brand" to="/">
      <Vault />
      ShareVault
    </Link>
  );
}
function Landing() {
  return (
    <div className="landing">
      <header>
        <Brand />
        <div className="flex gap-4 items-center">
          <Link to="/login">Sign in</Link>
          <Link className="btn" to="/register">
            Get started <ArrowRight />
          </Link>
        </div>
      </header>
      <main className="hero">
        <div>
          <small className="tag">
            <ShieldCheck />
            Private by default
          </small>
          <h1>
            Your files.
            <br />
            <span>Your timeline.</span>
          </h1>
          <p>
            Keep files in one place and share them with a link that expires on
            your schedule.
          </p>
          <Link className="btn" to="/register">
            Create your vault <ArrowRight />
          </Link>
        </div>
        <div className="art" aria-hidden>
          <div className="folder">
            <div className="paper">
              <FileText />
              Project brief.pdf <Link2 />
            </div>
          </div>
          <strong>
            <Clock3 /> Expires in 24 hours
          </strong>
        </div>
      </main>
    </div>
  );
}
function Auth({
  register,
  onLogin,
}: {
  register: boolean;
  onLogin: (u: User) => void;
}) {
  const {
    register: field,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<User & { password: string }>();
  const [msg, set] = useState("");
  return (
    <main className="center">
      <Brand />
      <form
        className="card stack"
        onSubmit={handleSubmit(async (values) => {
          try {
            const { data } = await api.post(
              register ? "/auth/register" : "/auth/login",
              values,
            );
            api.defaults.headers.common.Authorization = "Bearer " + data.token;
            onLogin(data.user);
          } catch (e) {
            set(error(e));
          }
        })}
      >
        <h2>{register ? "Create your vault" : "Welcome back"}</h2>
        {register && (
          <label>
            Name
            <input required maxLength={80} {...field("name")} />
          </label>
        )}
        <label>
          Email
          <input required type="email" {...field("email")} />
        </label>
        <label>
          Password
          <input
            required
            type="password"
            minLength={8}
            placeholder="At least 8 characters"
            {...field("password")}
          />
        </label>
        {msg && <p role="alert">{msg}</p>}
        <button disabled={isSubmitting}>
          {register ? "Create account" : "Sign in"}
          <ArrowRight />
        </button>
        <Link to={register ? "/login" : "/register"}>
          {register
            ? "Already registered? Sign in"
            : "New here? Create an account"}
        </Link>
      </form>
    </main>
  );
}
function Public() {
  const path = "/share/" + useParams().token;
  const [file, set] = useState<{
    original_name: string;
    size: number;
    expires_at: string;
  }>();
  const [msg, fail] = useState(""),
    [busy, wait] = useState(false);
  useEffect(() => {
    api
      .get(path)
      .then((r) => set(r.data))
      .catch((e) => fail(error(e)));
  }, [path]);
  return (
    <main className="center">
      <Brand />
      <section className="card stack text-center">
        <FileText className="big mx-auto" />
        <h2>
          {file
            ? "A file was shared with you"
            : msg
              ? "Link unavailable"
              : "Loading…"}
        </h2>
        {file && (
          <>
            <strong className="break-all">{file.original_name}</strong>
            <p>
              {size(file.size)} · Expires{" "}
              {new Date(file.expires_at).toLocaleString()}
            </p>
            <button
              disabled={busy}
              onClick={async () => {
                wait(true);
                try {
                  await download(path, file.original_name);
                } catch (e) {
                  fail(error(e));
                } finally {
                  wait(false);
                }
              }}
            >
              <Download />
              Download file
            </button>
          </>
        )}
        {msg && <p role="alert">{msg}</p>}
      </section>
    </main>
  );
}
function App() {
  const [user, set] = useState<User | null>(null);
  function logout() {
    delete api.defaults.headers.common.Authorization;
    set(null);
  }
  useEffect(() => {
    const id = api.interceptors.response.use(
      (r) => r,
      (e) => {
        if (
          e.response?.status === 401 &&
          e.config.headers.Authorization ===
            api.defaults.headers.common.Authorization
        )
          logout();
        return Promise.reject(e);
      },
    );
    return () => api.interceptors.response.eject(id);
  }, []);
  const home = <Navigate replace to="/dashboard" />;
  return (
    <Routes>
      <Route path="/" element={user ? home : <Landing />} />
      <Route path="/share/:token" element={<Public />} />
      {["login", "register"].map((x) => (
        <Route
          key={x}
          path={"/" + x}
          element={
            user ? (
              home
            ) : (
              <Auth key={x} register={x === "register"} onLogin={set} />
            )
          }
        />
      ))}
      <Route
        path="/*"
        element={
          user ? (
            <Workspace user={user} logout={logout} />
          ) : (
            <Navigate replace to="/login" />
          )
        }
      />
    </Routes>
  );
}
createRoot(document.getElementById("root")!).render(
  <BrowserRouter>
    <App />
  </BrowserRouter>,
);
