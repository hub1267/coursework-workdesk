import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  BrowserRouter,
  Link,
  NavLink,
  Navigate,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router-dom";
import { QueryClientProvider } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  Home,
  Ticket,
  Monitor,
  Users,
  Settings,
  Building2,
  Menu,
  Sun,
  Moon,
  LogOut,
  ChevronRight,
  UserRound,
} from "lucide-react";
import {
  api,
  client,
  useData,
  useAll,
  labels,
  full,
  can,
  loginSchema,
  registration,
  Failure,
  type Row,
} from "./api";
import { Session, Loading, Problem, Title } from "./shared";
import { Button } from "./ui/button";
import { List } from "./List";
import { Card, Profile } from "./Card";
import { lazy, Suspense } from "react";
const Dashboard = lazy(() =>
  import("./Dashboard").then((m) => ({ default: m.Dashboard })),
);
import "@fontsource-variable/inter";
import "./style.css";
function Brand() {
  return (
    <div className="brand">
      <i />
      Workdesk
    </div>
  );
}
function Access({ registering }: { registering: boolean }) {
  const [error, setError] = useState<Error>();
  const nav = useNavigate();
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(registering ? registration : loginSchema),
  });
  return (
    <main className="access">
      <div>
        <Brand />
        <h1>{registering ? "Регистрация" : "Вход в Workdesk"}</h1>
        <form
          noValidate
          onSubmit={handleSubmit(async (v) => {
            try {
              if (registering) await api("/auth/register", "POST", v);
              const u = await api("/auth/login", "POST", {
                email: v.email,
                password: v.password,
              });
              client.clear();
              client.setQueryData(["/auth/me"], u);
              nav("/dashboard", { replace: true });
            } catch (e) {
              setError(e as Error);
            }
          })}
        >
          {registering && (
            <div className="pair">
              <label>
                Имя
                <input autoComplete="given-name" {...register("first_name")} />
              </label>
              <label>
                Фамилия
                <input autoComplete="family-name" {...register("last_name")} />
              </label>
            </div>
          )}
          <label>
            Электронная почта
            <input type="email" autoComplete="email" {...register("email")} />
          </label>
          <label>
            Пароль
            <input
              type="password"
              autoComplete={registering ? "new-password" : "current-password"}
              {...register("password")}
            />
          </label>
          {registering && <small>Не менее 12 символов, до 72 байт</small>}
          {Object.values(errors).map((e) => (
            <span className="error" key={e.message}>
              {e.message}
            </span>
          ))}
          {error && <Problem error={error} />}
          <Button disabled={isSubmitting}>
            {registering ? "Зарегистрироваться" : "Войти"}
          </Button>
          <Link to={registering ? "/login" : "/register"}>
            {registering ? "Вернуться ко входу" : "Создать аккаунт"}
          </Link>
        </form>
      </div>
    </main>
  );
}
const navItems = [
  ["dashboard", "Главная", Home],
  ["tickets", "Заявки", Ticket],
  ["assets", "Оборудование", Monitor],
  ["staff", "Сотрудники", Users],
  ["departments", "Подразделения", Building2],
  ["admin", "Администрирование", Settings],
] as const;
const adminPages = {
  "": "Обзор",
  users: "Пользователи",
  departments: "Подразделения",
  categories: "Категории",
  audit: "Журнал аудита",
};
function Shell({ me }: { me: Row }) {
  const { pathname } = useLocation();
  const nav = useNavigate();
  const [menu, open] = useState(false),
    [notice, toast] = useState(""),
    [dark, theme] = useState(localStorage.theme === "dark");
  const elevated = me.role !== "employee";
  const staff = useAll("/staff", elevated),
    cats = useAll("/categories"),
    deps = useAll("/departments", elevated),
    devices = useAll("/assets");
  const map = (rows?: Row[], fn = (r: Row) => r.name) =>
    Object.fromEntries((rows || []).map((r) => [r.id, fn(r)]));
  const ctx = {
    me,
    toast,
    staff: map(staff.data, full),
    techs: map(
      staff.data?.filter((r) => r.role !== "employee" && r.status === "active"),
      full,
    ),
    cats: map(cats.data),
    deps: map(deps.data),
    devices: map(devices.data, (r) => r.inventory_number + " · " + r.name),
  };
  useEffect(() => {
    const t = setTimeout(() => toast(""), 3000);
    return () => clearTimeout(t);
  }, [notice]);
  useEffect(() => {
    open(false);
    window.scrollTo(0, 0);
  }, [pathname]);
  const section = navItems.find(([p]) => pathname.startsWith("/" + p));
  return (
    <Session.Provider value={ctx}>
      <div className={"app " + (dark ? "dark" : "")}>
        {menu && (
          <button
            aria-label="Закрыть"
            className="shade"
            onClick={() => open(false)}
          />
        )}
        <aside className={menu ? "visible" : ""}>
          <Brand />
          <nav>
            {navItems
              .filter(
                ([p]) =>
                  can(me.role, "/" + p) &&
                  !(
                    me.role === "admin" && ["staff", "departments"].includes(p)
                  ),
              )
              .map(([p, label, Icon]) => (
                <NavLink key={p} to={"/" + p}>
                  <Icon />
                  {label}
                </NavLink>
              ))}
          </nav>
          <Link className="account" to="/profile">
            <b>
              {me.first_name[0]}
              {me.last_name[0]}
            </b>
            <span>
              {full(me)}
              <small>{labels[me.role]}</small>
            </span>
          </Link>
        </aside>
        <main>
          <div className="bar">
            <button
              className="mobile"
              onClick={() => open(true)}
              aria-label="Меню"
            >
              <Menu />
            </button>
            <Link to="/dashboard">Workdesk</Link>
            <ChevronRight size={14} />
            {section?.[1] || "Профиль"}
            <div className="grow" />
            <button
              aria-label="Сменить тему"
              onClick={() => {
                localStorage.theme = dark ? "light" : "dark";
                theme(!dark);
              }}
            >
              {dark ? <Sun /> : <Moon />}
            </button>
            <Link aria-label="Профиль" to="/profile">
              <UserRound />
            </Link>
            <button
              aria-label="Выйти"
              onClick={async () => {
                try {
                  await api("/auth/logout", "POST");
                  client.clear();
                  nav("/login");
                } catch {
                  toast("Не удалось выйти");
                }
              }}
            >
              <LogOut />
            </button>
          </div>
          <div className="workspace" key={pathname}>
            {pathname.startsWith("/admin") && me.role === "admin" && (
              <div className="tabs">
                {Object.entries(adminPages).map(([p, l]) => (
                  <NavLink key={p} end to={p ? "/admin/" + p : "/admin"}>
                    {l}
                  </NavLink>
                ))}
              </div>
            )}
            {!can(me.role, pathname) ? (
              <Title text="403 · Недостаточно прав" />
            ) : (
              <Suspense fallback={<Loading />}>
                <Routes>
                  {["/", "/login", "/register"].map((p) => (
                    <Route
                      key={p}
                      path={p}
                      element={<Navigate to="/dashboard" replace />}
                    />
                  ))}
                  <Route path="/dashboard" element={<Dashboard />} />
                  <Route path="/admin" element={<Dashboard admin />} />
                  {[
                    "tickets",
                    "assets",
                    "staff",
                    "departments",
                    "admin/users",
                    "admin/departments",
                    "admin/categories",
                    "admin/audit",
                  ].map((p) => (
                    <Route
                      key={p}
                      path={"/" + p}
                      element={<List path={"/" + p} />}
                    />
                  ))}
                  {["tickets", "assets"].map((p) => (
                    <Route
                      key={p}
                      path={"/" + p + "/:id"}
                      element={<Card ticket={p === "tickets"} />}
                    />
                  ))}
                  <Route path="/profile" element={<Profile />} />
                  <Route
                    path="*"
                    element={<Title text="404 · Страница не найдена" />}
                  />
                </Routes>
              </Suspense>
            )}
          </div>
          {notice && (
            <div role="status" className="toast">
              {notice}
            </div>
          )}
        </main>
      </div>
    </Session.Provider>
  );
}
function App() {
  const { pathname } = useLocation(),
    q = useData("/auth/me");
  if (q.isPending) return <Loading />;
  if (q.error && !(q.error instanceof Failure && q.error.status === 401))
    return <Problem error={q.error} />;
  if (q.data) return <Shell me={q.data} />;
  return ["/login", "/register"].includes(pathname) ? (
    <Access key={pathname} registering={pathname === "/register"} />
  ) : (
    <Navigate to="/login" replace />
  );
}
createRoot(document.getElementById("root")!).render(
  <QueryClientProvider client={client}>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </QueryClientProvider>,
);
