import { useState, type ReactNode } from "react";
import { Link, useSearchParams } from "react-router-dom";
import {
  getCoreRowModel,
  useReactTable,
  flexRender,
  type ColumnDef,
} from "@tanstack/react-table";
import {
  Plus,
  Search,
  ChevronLeft,
  ChevronRight,
  ArrowUpDown,
  ArrowUp,
  ArrowDown,
} from "lucide-react";
import {
  labels,
  options,
  statuses,
  priorities,
  roles,
  assetStates,
  types,
  useData,
  date,
  full,
  type Page,
  type Row,
} from "./api";
import { Button } from "./ui/button";
import {
  Title,
  Loading,
  Problem,
  Select,
  Badge,
  Field,
  Form,
  useSession,
  type Choices,
} from "./shared";
export function List({ path }: { path: string }) {
  const { me, staff, cats, deps, techs } = useSession();
  const admin = path.startsWith("/admin"),
    ticket = path === "/tickets",
    asset = path === "/assets",
    user = path.endsWith("users") || path === "/staff",
    audit = path.endsWith("audit"),
    cat = path.endsWith("categories");
  const [edit, setEdit] = useState<Row | null | undefined>();
  const [p, set] = useSearchParams();
  const size = Number(p.get("page_size")) || 10;
  const query = new URLSearchParams(p);
  query.set("page_size", String(size));
  const q = useData<Page>((audit ? "/admin/audit-logs" : path) + "?" + query);
  const pg = q.data?.pagination;
  function update(changes: Choices) {
    const next = new URLSearchParams(p);
    next.delete("page");
    for (const [k, v] of Object.entries(changes)) {
      if (v) next.set(k, v);
      else next.delete(k);
    }
    set(next, { replace: true });
  }
  const filter = (k: string, label: string, choices: Choices) => (
    <Select
      aria-label={label}
      choices={choices}
      value={p.get(k) || ""}
      placeholder={label}
      onChange={(e) =>
        update({
          [k]: e.target.value,
          ...(k === "status" && p.get("view") === "done" ? { view: "" } : {}),
        })
      }
    />
  );
  const col = (
    key: string,
    label: string,
    render?: (r: Row) => ReactNode,
    sort = false,
  ): ColumnDef<Row> => ({
    id: key,
    header: () =>
      sort ? (
        <button
          onClick={() =>
            update({
              sort: key,
              order:
                p.get("sort") === key && p.get("order") === "asc"
                  ? "desc"
                  : "asc",
            })
          }
        >
          {label}
          {p.get("sort") !== key ? (
            <ArrowUpDown />
          ) : p.get("order") === "asc" ? (
            <ArrowUp />
          ) : (
            <ArrowDown />
          )}
        </button>
      ) : (
        label
      ),
    cell: (c) =>
      render ? render(c.row.original) : String(c.row.original[key] || "—"),
  });
  const name = col("name", "Название", undefined, true),
    state = col("status", "Статус", (r) => <Badge value={r.status} />, true),
    created = col("created_at", "Создана", (r) => date(r.created_at), true);
  const columns = ticket
    ? [
        col(
          "number",
          "№",
          (r) => <Link to={path + "/" + r.id}>{r.number}</Link>,
          true,
        ),
        col(
          "title",
          "Тема",
          (r) => (
            <Link className="subject" to={path + "/" + r.id}>
              {r.title}
            </Link>
          ),
          true,
        ),
        col("category_id", "Категория", (r) => cats[r.category_id] || "Архив"),
        ...(me.role !== "employee"
          ? [
              col("author_name", "Заявитель"),
              col(
                "assignee_id",
                "Исполнитель",
                (r) => staff[r.assignee_id] || "—",
              ),
            ]
          : []),
        col("priority", "Приоритет", (r) => <Badge value={r.priority} />),
        state,
        created,
      ]
    : asset
      ? [
          col(
            "inventory_number",
            "Инв. номер",
            (r) => <Link to={path + "/" + r.id}>{r.inventory_number}</Link>,
            true,
          ),
          name,
          col("type", "Тип", (r) => labels[r.type]),
          state,
          col(
            "assigned_user_id",
            "Сотрудник",
            (r) =>
              staff[r.assigned_user_id] ||
              (r.assigned_user_id ? full(me) : "—"),
          ),
          col("location", "Расположение"),
        ]
      : audit
        ? [
            col("actor_name", "Пользователь"),
            col("action", "Действие", (r) => labels[r.action] || r.action),
            col("entity_type", "Раздел", (r) => labels[r.entity_type]),
            col("entity_id", "Объект"),
            created,
            col("changes", "Изменения", (r) => (
              <details>
                <summary>Подробности</summary>
                <pre>{JSON.stringify(r.changes, null, 2)}</pre>
              </details>
            )),
          ]
        : user
          ? [
              col("last_name", "Сотрудник", full, true),
              col("email", "Почта", undefined, true),
              col("position", "Должность"),
              col(
                "department_id",
                "Подразделение",
                (r) => deps[r.department_id] || "—",
              ),
              col("role", "Роль", (r) => labels[r.role]),
              state,
            ]
          : [
              name,
              col("description", "Описание"),
              ...(cat
                ? [
                    col("active", "Статус", (r) =>
                      r.active ? "Активна" : "Архив",
                    ),
                  ]
                : []),
            ];
  if (admin && !audit)
    columns.push(
      col("edit", "", (r) => (
        <button onClick={() => setEdit(r)}>Изменить</button>
      )),
    );
  const table = useReactTable({
    columns,
    data: q.data?.items || [],
    getCoreRowModel: getCoreRowModel(),
  });
  const add =
    ticket || (asset && me.role !== "employee") || (admin && !user && !audit);
  const view = p.get("view") || "";
  return (
    <>
      <Title
        text={
          ticket
            ? "Заявки"
            : asset
              ? "Оборудование"
              : audit
                ? "Журнал аудита"
                : user
                  ? admin
                    ? "Пользователи"
                    : "Сотрудники"
                  : cat
                    ? "Категории"
                    : "Подразделения"
        }
      >
        <div className="search">
          <Search />
          <input
            aria-label="Поиск"
            placeholder={ticket ? "Поиск по номеру, теме, описанию…" : "Поиск"}
            value={p.get("q") || ""}
            onChange={(e) => update({ q: e.target.value })}
          />
        </div>
        {add &&
          (asset || ticket ? (
            <Button asChild>
              <Link to={path + "/new"}>
                <Plus />
                {ticket ? "Создать заявку" : "Добавить оборудование"}
              </Link>
            </Button>
          ) : (
            <Button onClick={() => setEdit(null)}>
              <Plus />
              Добавить
            </Button>
          ))}
      </Title>
      {edit !== undefined && (
        <section>
          <Title text={edit ? "Редактирование" : "Новая запись"}>
            <button onClick={() => setEdit(undefined)}>Закрыть</button>
          </Title>
          <Form
            key={edit?.id || "new"}
            url={edit ? path + "/" + edit.id : path}
            method={edit ? "PATCH" : "POST"}
            onDone={() => setEdit(undefined)}
            transform={(d) => (cat ? { ...d, active: d.active === "true" } : d)}
          >
            {user ? (
              <div className="pair">
                <Field name="first_name" row={edit!} required />
                <Field name="last_name" row={edit!} required />
                <Field name="position" row={edit!} />
                <Field name="department_id" row={edit!} choices={deps} />
                <Field
                  name="role"
                  row={edit!}
                  choices={options(roles)}
                  required
                />
                <Field
                  name="status"
                  row={edit!}
                  choices={options("active blocked")}
                  required
                />
              </div>
            ) : (
              <>
                <Field name="name" required row={edit || undefined} />
                <Field name="description" row={edit || undefined} />
                {cat && (
                  <Field
                    name="active"
                    label="Состояние"
                    row={edit || undefined}
                    fallback="true"
                    choices={{ true: "Активна", false: "Архив" }}
                    required
                  />
                )}
              </>
            )}
          </Form>
          {edit && !user && (
            <Form
              method="DELETE"
              url={path + "/" + edit.id}
              submit={cat ? "Деактивировать" : "Удалить"}
              confirmText="Подтвердить действие?"
              onDone={() => setEdit(undefined)}
            />
          )}
        </section>
      )}
      {ticket && (
        <div className="tabs">
          {Object.entries({
            "": me.role === "employee" ? "Мои заявки" : "Все заявки",
            ...(me.role === "employee"
              ? {}
              : { mine: "Мои заявки", assigned: "Назначены мне" }),
            done: "Завершённые",
          }).map(([v, label]) => (
            <button
              key={v}
              className={view === v ? "active" : ""}
              onClick={() => update({ view: v, status: "" })}
            >
              {label}
              {view === v && pg && <b>{pg.total_items}</b>}
            </button>
          ))}
        </div>
      )}
      <div className="filters">
        {ticket && (
          <>
            {filter("status", "Статус", options(statuses))}
            {filter("priority", "Приоритет", options(priorities))}
            {me.role !== "employee" &&
              filter("assignee_id", "Исполнитель", techs)}
            {filter("category_id", "Категория", cats)}
          </>
        )}
        {asset && (
          <>
            {filter("type", "Тип", options(types))}
            {filter("status", "Статус", options(assetStates))}
            {me.role !== "employee" &&
              filter("assigned_user_id", "Сотрудник", staff)}
          </>
        )}
        {user && (
          <>
            {filter("role", "Роль", options(roles))}
            {filter("status", "Статус", options("active blocked"))}
            {filter("department_id", "Подразделение", deps)}
          </>
        )}
        {audit && (
          <>
            {filter("actor_id", "Пользователь", staff)}
            {filter(
              "action",
              "Действие",
              options(
                "login create update status assign delete role blocked active comment",
              ),
            )}
            {filter(
              "entity_type",
              "Раздел",
              options("users departments tickets assets categories"),
            )}
          </>
        )}
        {(ticket || audit) && (
          <input
            aria-label="Дата создания UTC"
            type="date"
            value={p.get("date") || ""}
            onChange={(e) => update({ date: e.target.value })}
          />
        )}
        <button onClick={() => set({})}>Сбросить</button>
      </div>
      {q.isPending ? (
        <Loading />
      ) : q.error ? (
        <Problem error={q.error} />
      ) : !q.data.items.length ? (
        <section>Записей нет</section>
      ) : (
        <div className={ticket ? "scroll ticket-table" : "scroll"}>
          <table>
            <thead>
              {table.getHeaderGroups().map((g) => (
                <tr key={g.id}>
                  {g.headers.map((h) => (
                    <th key={h.id}>
                      {flexRender(h.column.columnDef.header, h.getContext())}
                    </th>
                  ))}
                </tr>
              ))}
            </thead>
            <tbody>
              {table.getRowModel().rows.map((r) => (
                <tr key={r.id}>
                  {r.getVisibleCells().map((c) => (
                    <td key={c.id}>
                      {flexRender(c.column.columnDef.cell, c.getContext())}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {pg && (
        <footer>
          Найдено записей: {pg.total_items}
          <div className="grow" />
          <button
            aria-label="Назад"
            disabled={pg.page <= 1}
            onClick={() => update({ page: String(pg.page - 1) })}
          >
            <ChevronLeft />
          </button>
          {pg.page} из {pg.total_pages || 1}
          <button
            aria-label="Далее"
            disabled={pg.page >= pg.total_pages}
            onClick={() => update({ page: String(pg.page + 1) })}
          >
            <ChevronRight />
          </button>
          <Select
            aria-label="Строк на странице"
            choices={{ 10: "10 строк", 20: "20 строк", 50: "50 строк" }}
            value={size}
            onChange={(e) => update({ page_size: e.target.value })}
          />
        </footer>
      )}
    </>
  );
}
