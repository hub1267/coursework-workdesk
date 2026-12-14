import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import {
  assetStates,
  types,
  priorities,
  date,
  labels,
  options,
  next,
  useData,
  useAll,
  type Page,
  type Row,
} from "./api";
import {
  useSession,
  Form,
  Field,
  Title,
  Problem,
  Loading,
  Badge,
} from "./shared";
import { Button } from "./ui/button";
export function Profile() {
  const { me } = useSession();
  return (
    <>
      <Title text="Профиль" />
      <div className="split">
        <section>
          <h2>
            {me.email} · {labels[me.role]}
          </h2>
          <Form url="/profile">
            <Field row={me} name="first_name" required />
            <Field row={me} name="last_name" required />
            <Field row={me} name="position" />
          </Form>
        </section>
        <section>
          <h2>Смена пароля</h2>
          <Form url="/auth/password" submit="Сменить пароль">
            <Field
              name="current_password"
              label="Текущий пароль"
              type="password"
              required
            />
            <Field
              name="new_password"
              label="Новый пароль"
              type="password"
              required
            />
            <small>
              От 12 символов до 72 байт. Потребуется повторный вход.
            </small>
          </Form>
        </section>
      </div>
    </>
  );
}
function Editor({
  r,
  ticket,
  path,
  close,
}: {
  r?: Row;
  ticket: boolean;
  path: string;
  close: () => void;
}) {
  const { me, cats, devices, staff, deps } = useSession();
  const spec = Object.entries(r?.specifications || {})
    .map(([k, v]) => k + "=" + v)
    .join("\n");
  return (
    <section className="narrow">
      <Form
        url={r ? path + "/" + r.id : path}
        method={r ? "PATCH" : "POST"}
        to={r ? undefined : path + "/:id"}
        submit={
          r ? "Сохранить" : ticket ? "Создать заявку" : "Добавить оборудование"
        }
        onDone={close}
        transform={(v) => {
          if (ticket) {
            if (r && r.category_id === v.category_id) delete v.category_id;
            if (r && r.asset_id === v.asset_id) delete v.asset_id;
            return v;
          }
          const specifications = Object.fromEntries(
            v.specifications
              .split("\n")
              .filter((l) => l.trim())
              .map((line) => {
                const i = line.indexOf("=");
                if (i < 1)
                  throw Error(
                    "Введите характеристику в формате Название=Значение",
                  );
                return [line.slice(0, i).trim(), line.slice(i + 1).trim()];
              }),
          );
          return { ...v, specifications };
        }}
      >
        {ticket ? (
          <>
            <Field name="title" row={r} required />
            <Field name="description" row={r} multi required />
            <div className="pair">
              <Field
                name="category_id"
                label="Категория"
                choices={
                  r && !cats[r.category_id]
                    ? { ...cats, [r.category_id]: "Архив" }
                    : cats
                }
                row={r}
                required
              />
              <Field name="asset_id" choices={devices} row={r} />
            </div>
            {!r && me.role !== "employee" && (
              <Field
                name="priority"
                choices={options(priorities)}
                fallback="medium"
                required
              />
            )}
          </>
        ) : (
          <>
            <div className="pair">
              <Field name="inventory_number" required row={r} />
              <Field name="name" required row={r} />
              <Field name="type" choices={options(types)} row={r} required />
              <Field
                name="status"
                choices={options(assetStates)}
                row={r}
                fallback="in_stock"
                required
              />
              <Field
                name="assigned_user_id"
                label="Сотрудник для выдачи"
                choices={staff}
                row={r}
              />
              <Field name="department_id" choices={deps} row={r} />
              {[
                "manufacturer",
                "model",
                "serial_number",
                "hostname",
                "location",
              ].map((k) => (
                <Field
                  key={k}
                  name={k}
                  label={labels[k] || "Имя хоста"}
                  row={r}
                />
              ))}
            </div>
            <Field
              name="specifications"
              label="Характеристики, по одной на строку (RAM=16 ГБ)"
              multi
              fallback={spec}
            />
            <Field name="notes" multi row={r} />
          </>
        )}
      </Form>
      {r && <button onClick={close}>Отмена</button>}
    </section>
  );
}
function Timeline({
  url,
  history = false,
}: {
  url: string;
  history?: boolean;
}) {
  const data = useAll(url),
    { staff, cats, devices } = useSession();
  function display(v: string) {
    return labels[v] || staff[v] || cats[v] || devices[v] || v || "—";
  }
  return (
    <section>
      <h2>{history ? "История изменений" : "Обсуждение"}</h2>
      {!history && (
        <Form method="POST" url={url} submit="Отправить">
          <Field name="body" label="Комментарий" multi required />
        </Form>
      )}
      {data.isPending ? (
        <Loading />
      ) : data.error ? (
        <Problem error={data.error} />
      ) : !data.data.length ? (
        <p>Нет записей</p>
      ) : (
        data.data.map((r) => (
          <article key={r.id}>
            <strong>{r.actor_name}</strong> · {date(r.created_at)}
            <p>{history ? labels[r.action] : r.body}</p>
            {history &&
              Object.entries(r.changes).map(([k, v]) => (
                <small key={k}>
                  {labels[k] || k}: {display(v.from)} → {display(v.to)}
                </small>
              ))}
          </article>
        ))
      )}
    </section>
  );
}
export function Card({ ticket }: { ticket: boolean }) {
  const { id } = useParams(),
    fresh = id === "new",
    path = ticket ? "/tickets" : "/assets",
    url = path + "/" + id;
  const { me, staff, cats, devices, techs, deps } = useSession(),
    elevated = me.role !== "employee";
  const [editing, edit] = useState(false);
  const q = useData(url, !fresh),
    linked = useData<Page>(
      "/tickets?asset_id=" + id + "&page_size=100",
      !fresh && !ticket,
    );
  if (fresh)
    return (
      <>
        <Title text={ticket ? "Новая заявка" : "Новое оборудование"} />
        <Editor path={path} ticket={ticket} close={() => edit(false)} />
      </>
    );
  if (q.isPending) return <Loading />;
  if (q.error) return <Problem error={q.error} />;
  const r = q.data,
    own =
      ticket && r.author_id === me.id && r.status === "new" && !r.assignee_id;
  return (
    <>
      <Link to={path}>← {ticket ? "Заявки" : "Оборудование"}</Link>
      <Title
        text={
          ticket
            ? r.number + " · " + r.title
            : r.inventory_number + " · " + r.name
        }
      >
        {(elevated || own) && !editing && (
          <Button variant="outline" onClick={() => edit(true)}>
            Изменить
          </Button>
        )}
      </Title>
      {editing ? (
        <Editor path={path} r={r} ticket={ticket} close={() => edit(false)} />
      ) : (
        <div className="split">
          <div>
            <section>
              <div className="actions">
                <Badge value={r.status} />
                {ticket && <Badge value={r.priority} />}
                <small>{date(r.created_at)}</small>
              </div>
              {ticket ? (
                <>
                  <p>{r.description}</p>
                  <dl>
                    <dt>Заявитель</dt>
                    <dd>{r.author_name}</dd>
                    <dt>Категория</dt>
                    <dd>{cats[r.category_id] || "Архив"}</dd>
                    <dt>Исполнитель</dt>
                    <dd>
                      {staff[r.assignee_id] ||
                        String(r.assignee_name || "Не назначен")}
                    </dd>
                    {r.asset_id && (
                      <>
                        <dt>Оборудование</dt>
                        <dd>
                          {devices[r.asset_id] ? (
                            <Link to={"/assets/" + r.asset_id}>
                              {devices[r.asset_id]}
                            </Link>
                          ) : (
                            "Недоступно"
                          )}
                        </dd>
                      </>
                    )}
                  </dl>
                </>
              ) : (
                <dl>
                  {Object.entries({
                    Тип: labels[r.type],
                    Сотрудник:
                      staff[r.assigned_user_id] ||
                      (r.assigned_user_id ? me.first_name : "—"),
                    Подразделение: deps[r.department_id],
                    ...Object.fromEntries(
                      [
                        "manufacturer",
                        "model",
                        "serial_number",
                        "hostname",
                        "location",
                        "notes",
                      ].map((k) => [labels[k] || "Имя хоста", r[k]]),
                    ),
                    ...r.specifications,
                  }).map(([k, v]) => (
                    <div className="contents" key={k}>
                      <dt>{k}</dt>
                      <dd>{String(v || "—")}</dd>
                    </div>
                  ))}
                </dl>
              )}
            </section>
            {ticket && <Timeline url={url + "/comments"} />}
          </div>
          <div>
            {ticket ? (
              <>
                {elevated && (
                  <section>
                    <h2>Обработка заявки</h2>
                    <Form key={r.status + r.assignee_id + r.priority} url={url}>
                      <Field name="assignee_id" row={r} choices={techs} />
                      <Field
                        name="priority"
                        row={r}
                        choices={options(priorities)}
                        required
                      />
                      {next[r.status] && (
                        <Field
                          name="status"
                          row={r}
                          choices={options(r.status + " " + next[r.status])}
                          required
                        />
                      )}
                    </Form>
                  </section>
                )}
                <Timeline url={url + "/history"} history />
              </>
            ) : (
              <section>
                <h2>Связанные заявки</h2>
                {linked.error ? (
                  <Problem error={linked.error} />
                ) : linked.isPending ? (
                  <Loading />
                ) : linked.data.items.length ? (
                  linked.data.items.map((t) => (
                    <p key={t.id}>
                      <Link to={"/tickets/" + t.id}>
                        {t.number} · {t.title}
                      </Link>
                    </p>
                  ))
                ) : (
                  "Нет заявок"
                )}
                {(linked.data?.pagination.total_pages || 0) > 1 && (
                  <Link to={"/tickets?asset_id=" + id}>Все заявки</Link>
                )}
              </section>
            )}
            {(me.role === "admin" || own) && (
              <Form
                url={url}
                method="DELETE"
                submit="Удалить"
                to={path}
                confirmText="Удалить запись без возможности восстановления?"
              />
            )}
          </div>
        </div>
      )}
    </>
  );
}
