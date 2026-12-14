import { QueryClient, useQuery } from "@tanstack/react-query";
import { z } from "zod";
export type Row = {
  id: string;
  first_name: string;
  last_name: string;
  email: string;
  role: string;
  position: string;
  department_id: string;
  name: string;
  description: string;
  active: boolean;
  number: string;
  title: string;
  author_id: string;
  author_name: string;
  assignee_id: string;
  asset_id: string;
  category_id: string;
  status: string;
  priority: string;
  inventory_number: string;
  type: string;
  assigned_user_id: string;
  specifications: Record<string, string>;
  created_at: string;
  actor_name: string;
  action: string;
  entity_type: string;
  entity_id: string;
  ticket_id: string;
  changes: Record<string, { from: string; to: string }>;
  body: string;
  [k: string]: unknown;
};
export type Page = {
  items: Row[];
  pagination: {
    page: number;
    total_items: number;
    total_pages: number;
    page_size: number;
  };
};
export type Count = { key: string; count: number };
export type Stats = {
  statuses: Count[];
  categories: Count[];
  assets: number;
  critical: number;
  created_at: Count[];
  resolved_at: Count[];
  events: Row[];
  users: number;
  departments: number;
  sessions: number;
};
export const client = new QueryClient({
  defaultOptions: { queries: { retry: false, staleTime: 15000 } },
});
export class Failure extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}
export async function api<T = Row>(
  path: string,
  method = "GET",
  body?: unknown,
): Promise<T> {
  const headers: Record<string, string> = {};
  if (method !== "GET") {
    headers["Content-Type"] = "application/json";
    headers["X-CSRF-Token"] = (
      await api<{ token: string }>("/auth/csrf")
    ).token;
  }
  const r = await fetch("/api/v1" + path, {
    method,
    headers,
    body: JSON.stringify(body),
  });
  if (r.status === 204) return undefined as T;
  const data = await r.json().catch(() => ({}));
  if (!r.ok) {
    if (r.status === 401 && !path.startsWith("/auth/"))
      client.setQueryData(["/auth/me"], null);
    throw new Failure(
      r.status,
      data.error?.message || "Сервис временно недоступен",
    );
  }
  return data;
}
export function useData<T = Row>(path: string, enabled = true) {
  return useQuery({ queryKey: [path], queryFn: () => api<T>(path), enabled });
}
export function useAll(path: string, enabled = true) {
  return useQuery({
    queryKey: ["all", path],
    enabled,
    queryFn: async () => {
      const rows: Row[] = [];
      let page = 1;
      for (;;) {
        const list = await api<Page>(path + "?page_size=100&page=" + page);
        rows.push(...list.items);
        if (page++ >= list.pagination.total_pages) return rows;
      }
    },
  });
}
export const loginSchema = z.object({
  email: z.email("Проверьте адрес почты"),
  password: z.string().min(1, "Введите пароль"),
  first_name: z.string().optional(),
  last_name: z.string().optional(),
});
export const registration = loginSchema
  .refine((v) => v.first_name?.trim() && v.last_name?.trim(), {
    message: "Укажите имя и фамилию",
    path: ["first_name"],
  })
  .refine(
    (v) =>
      [...v.password].length >= 12 &&
      new TextEncoder().encode(v.password).length <= 72,
    { message: "Минимум 12 символов, максимум 72 байта", path: ["password"] },
  );
export const labels: Record<string, string> = {
  new: "Новая",
  waiting: "Ожидание",
  in_progress: "В работе",
  closed: "Закрыта",
  rejected: "Отклонена",
  resolved: "Решена",
  low: "Низкий",
  medium: "Средний",
  high: "Высокий",
  critical: "Критический",
  employee: "Сотрудник",
  technician: "Специалист",
  admin: "Администратор",
  laptop: "Ноутбук",
  desktop: "Компьютер",
  monitor: "Монитор",
  printer: "Принтер",
  network: "Сетевое оборудование",
  other: "Другое",
  assigned: "Выдано",
  maintenance: "В ремонте",
  in_stock: "На складе",
  retired: "Списано",
  active: "Активен",
  blocked: "Заблокирован",
  login: "Вход",
  create: "Создание",
  assign: "Назначение",
  delete: "Удаление",
  role: "Роль",
  status: "Статус",
  comment: "Комментарий",
  update: "Изменение",
  users: "Пользователи",
  tickets: "Заявки",
  assets: "Оборудование",
  categories: "Категории",
  departments: "Подразделения",
  assignee_id: "Исполнитель",
  priority: "Приоритет",
  category_id: "Категория",
  asset_id: "Оборудование",
  title: "Тема",
  name: "Название",
  department_id: "Подразделение",
  first_name: "Имя",
  last_name: "Фамилия",
  position: "Должность",
  assigned_user_id: "Владелец",
  inventory_number: "Инвентарный номер",
  type: "Тип",
  manufacturer: "Производитель",
  model: "Модель",
  serial_number: "Серийный номер",
  location: "Расположение",
  notes: "Примечания",
  description: "Описание",
};
export const options = (s: string) =>
  Object.fromEntries(s.split(" ").map((k) => [k, labels[k]])) as Record<
    string,
    string
  >;
export const statuses = "new in_progress waiting resolved closed rejected",
  priorities = "low medium high critical",
  types = "laptop desktop monitor printer network other",
  assetStates = "in_stock assigned maintenance retired",
  roles = "employee technician admin";
export const next: Record<string, string> = {
  new: "in_progress rejected",
  in_progress: "waiting resolved",
  waiting: "in_progress",
  resolved: "closed in_progress",
};
export const full = (r: Row) => r.first_name + " " + r.last_name;
export const date = (s: string) =>
  new Date(s).toLocaleString("ru-RU", {
    day: "2-digit",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  });
export const can = (role: string, path: string) =>
  path.startsWith("/admin")
    ? role === "admin"
    : ["/staff", "/departments", "/assets/new"].includes(path)
      ? role !== "employee"
      : true;
