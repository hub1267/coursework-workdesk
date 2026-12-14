import { Link } from "react-router-dom";
import {
  LineChart,
  Line,
  Tooltip,
  CartesianGrid,
  XAxis,
  YAxis,
  ResponsiveContainer,
  Legend,
} from "recharts";
import { Plus } from "lucide-react";
import { date, labels, useData, type Stats, type Page } from "./api";
import { Title, Loading, Problem, useSession, Badge } from "./shared";
import { Button } from "./ui/button";
export function Dashboard({ admin = false }: { admin?: boolean }) {
  const q = useData<Stats>(admin ? "/admin" : "/dashboard"),
    last = useData<Page>("/tickets?page_size=5"),
    { me, cats, devices } = useSession();
  if (q.isPending) return <Loading />;
  if (q.error) return <Problem error={q.error} />;
  const d = q.data,
    s = Object.fromEntries(d.statuses.map((x) => [x.key, x.count])),
    total = d.statuses.reduce((n, x) => n + x.count, 0),
    staff = me.role !== "employee";
  const stats = admin
    ? {
        Пользователи: d.users,
        Подразделения: d.departments,
        Сессии: d.sessions,
        Заявки: total,
      }
    : staff
      ? {
          "Все заявки": total,
          Новые: s.new,
          "В работе": s.in_progress,
          Решены: s.resolved,
          Критические: d.critical,
          Оборудование: d.assets,
        }
      : {
          Открыты: (s.new || 0) + (s.in_progress || 0) + (s.waiting || 0),
          "В работе": s.in_progress,
          Решены: s.resolved,
          "Мои устройства": d.assets,
        };
  const data = Array.from({ length: 14 }, (_, i) => {
    const key = new Date(Date.now() - (13 - i) * 86400000)
      .toISOString()
      .slice(0, 10);
    return {
      day: key.slice(5).split("-").reverse().join("."),
      Создано: d.created_at?.find((x) => x.key === key)?.count || 0,
      Решено: d.resolved_at?.find((x) => x.key === key)?.count || 0,
    };
  });
  return (
    <>
      <Title text={admin ? "Обзор системы" : "Главная"}>
        <Button asChild>
          <Link to="/tickets/new">
            <Plus />
            Создать заявку
          </Link>
        </Button>
      </Title>
      <div className="metrics">
        {Object.entries(stats).map(([k, v]) => (
          <div key={k}>
            {k}
            <strong>{v || 0}</strong>
          </div>
        ))}
      </div>
      <div className="split">
        <div>
          {staff && (
            <section>
              <h2>Динамика заявок за 14 дней</h2>
              <ResponsiveContainer width="100%" height={225}>
                <LineChart data={data}>
                  <CartesianGrid vertical={false} stroke="var(--line)" />
                  <XAxis dataKey="day" fontSize={11} />
                  <YAxis width={26} allowDecimals={false} />
                  <Tooltip contentStyle={{ background: "var(--surface)" }} />
                  <Legend />
                  <Line dataKey="Создано" stroke="#525bee" strokeWidth={3} />
                  <Line dataKey="Решено" stroke="#079777" strokeWidth={3} />
                </LineChart>
              </ResponsiveContainer>
            </section>
          )}
          <section>
            <h2>Последние заявки</h2>
            {last.error ? (
              <Problem error={last.error} />
            ) : last.isPending ? (
              <Loading />
            ) : last.data.items.length ? (
              last.data.items.map((t) => (
                <Link className="line" key={t.id} to={"/tickets/" + t.id}>
                  <span>{t.number}</span>
                  <strong>{t.title}</strong>
                  <Badge value={t.status} />
                </Link>
              ))
            ) : (
              "Пока нет заявок"
            )}
          </section>
          {staff && (
            <section>
              <h2>Последние действия по заявкам</h2>
              {d.events.map((e) => (
                <Link
                  to={"/tickets/" + e.ticket_id}
                  key={e.id}
                  className="line"
                >
                  {e.actor_name} · {labels[e.action]}
                  <small>{date(e.created_at)}</small>
                </Link>
              ))}
            </section>
          )}
        </div>
        <div>
          {staff ? (
            [d.statuses, d.categories].map((rows, i) => (
              <section key={i}>
                <h2>{i ? "По категориям" : "По статусам"}</h2>
                {rows.length
                  ? rows.map((r) => (
                      <div key={r.key} className="barrow">
                        {(i ? cats : labels)[r.key] || "Архив"}
                        <b>{r.count}</b>
                        <progress value={r.count} max={total} />
                      </div>
                    ))
                  : "Нет данных"}
              </section>
            ))
          ) : (
            <section>
              <h2>Моё оборудование</h2>
              {Object.keys(devices).length
                ? Object.entries(devices).map(([k, v]) => (
                    <Link key={k} className="line" to={"/assets/" + k}>
                      {v}
                    </Link>
                  ))
                : "Нет закреплённого оборудования"}
            </section>
          )}
        </div>
      </div>
    </>
  );
}
