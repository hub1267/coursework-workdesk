import {
  createContext,
  useContext,
  useState,
  type ReactNode,
  type FormEvent,
} from "react";
import { Link, useNavigate } from "react-router-dom";
import { api, client, labels, Failure, type Row } from "./api";
import { Button } from "./ui/button";
export type Choices = Record<string, string>;
export const Session = createContext<{
  me: Row;
  staff: Choices;
  techs: Choices;
  cats: Choices;
  deps: Choices;
  devices: Choices;
  toast: (text: string) => void;
}>(null!);
export const useSession = () => useContext(Session);
export function Loading() {
  return (
    <div role="status" className="loader animate-pulse">
      Загрузка…
    </div>
  );
}
export function Problem({ error }: { error: Error }) {
  return (
    <div className="error" role="alert">
      {error instanceof Failure && error.status + " "}
      {error.message}
    </div>
  );
}
export function Badge({ value }: { value: string }) {
  return <span className={"badge " + value}>{labels[value] || value}</span>;
}
export function Title({
  text,
  children,
}: {
  text: string;
  children?: ReactNode;
}) {
  return (
    <header>
      <h1>{text}</h1>
      {children}
    </header>
  );
}
export function Select({
  choices,
  placeholder,
  ...rest
}: {
  choices: Choices;
  placeholder?: string;
} & React.ComponentProps<"select">) {
  return (
    <select {...rest}>
      {placeholder !== undefined && <option value="">{placeholder}</option>}
      {Object.entries(choices).map(([v, l]) => (
        <option key={v} value={v}>
          {l}
        </option>
      ))}
    </select>
  );
}
export function Field({
  name,
  label = labels[name] || name,
  row,
  choices,
  required = false,
  multi = false,
  type = "text",
  fallback = "",
  placeholder = "Не выбрано",
}: {
  name: string;
  label?: string;
  row?: Row;
  choices?: Choices;
  required?: boolean;
  multi?: boolean;
  type?: string;
  fallback?: string;
  placeholder?: string;
}) {
  const props = {
    name,
    required,
    defaultValue: String(row?.[name] ?? fallback),
  };
  return (
    <label>
      {label}
      {choices ? (
        <Select choices={choices} placeholder={placeholder} {...props} />
      ) : multi ? (
        <textarea {...props} rows={4} />
      ) : (
        <input type={type} {...props} />
      )}
    </label>
  );
}
export function Form({
  children,
  url,
  method = "PATCH",
  submit = "Сохранить",
  to,
  transform,
  confirmText,
  onDone,
}: {
  children?: ReactNode;
  url: string;
  method?: string;
  submit?: string;
  to?: string;
  transform?: (d: Record<string, string>) => unknown;
  confirmText?: string;
  onDone?: (r: Row) => void;
}) {
  const [error, setError] = useState<Error>(),
    [busy, setBusy] = useState(false);
  const nav = useNavigate(),
    { toast } = useSession();
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (busy || (confirmText && !confirm(confirmText))) return;
    const form = e.currentTarget,
      d = Object.fromEntries(new FormData(form)) as Record<string, string>;
    try {
      setBusy(true);
      setError(undefined);
      const r = await api(
        url,
        method,
        method === "DELETE" ? undefined : transform ? transform(d) : d,
      );
      if (url === "/auth/password") {
        client.clear();
        nav("/login");
        return;
      }
      if (method === "POST") form.reset();
      onDone?.(r);
      if (to) nav(to.replace(":id", r?.id || ""));
      void client.invalidateQueries();
      toast(method === "DELETE" ? "Готово" : "Изменения сохранены");
    } catch (e) {
      setError(e as Error);
    } finally {
      setBusy(false);
    }
  }
  return (
    <form onSubmit={save} className={method === "DELETE" ? "remove" : "editor"}>
      {children}
      {error && <Problem error={error} />}
      <div className="actions">
        <Button
          disabled={busy}
          variant={method === "DELETE" ? "destructive" : "default"}
        >
          {busy ? "Сохранение…" : submit}
        </Button>
        {to && method !== "DELETE" && (
          <Link to={to.includes(":id") ? to.split("/:")[0] : to}>Отмена</Link>
        )}
      </div>
    </form>
  );
}
