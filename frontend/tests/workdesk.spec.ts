import { test, expect } from "@playwright/test";
import { readFileSync } from "node:fs";
import { randomUUID } from "node:crypto";
test("registration, access, ticket, technician, admin, inventory and mobile", async ({
  page,
}) => {
  const password = readFileSync("../.demo-password", "utf8").trim();
  const unique = randomUUID().slice(0, 8),
    email = "qa" + unique + "@workdesk.test";
  const shot = async (name: string) => {
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({
      path: "../docs/screenshots/" + name + ".png",
      animations: "disabled",
    });
  };
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  const link = (name: string) => page.getByRole("link", { name, exact: true });
  const field = (name: string) => page.locator('[name="' + name + '"]');
  const fill = (k: string, v: string) => field(k).fill(v);
  const login = async (name: string, p = password) => {
    await fill("email", name + "@workdesk.test");
    await fill("password", p);
    await button("Войти").click();
    await expect(page).toHaveURL(/dashboard/);
  };
  const logout = async () => {
    await button("Выйти").click();
    await expect(page.getByText("Вход в Workdesk")).toBeVisible();
  };
  page.on("pageerror", (err) => {
    throw err;
  });
  await page.goto("/admin");
  await expect(button("Войти")).toBeVisible();
  await shot("login");
  await link("Создать аккаунт").click();
  await fill("first_name", "Алина");
  await fill("last_name", "Крылова");
  await fill("email", email);
  await shot("register");
  await fill("password", password);
  await button("Зарегистрироваться").click();
  await expect(page).toHaveURL(/dashboard/);
  await expect(link("Администрирование")).toHaveCount(0);
  await page.goto("/admin");
  await expect(page.getByText(/403/)).toBeVisible();
  await logout();
  await login("qa" + unique);
  await link("Создать заявку").click();
  await fill("title", "Подключить сетевой принтер");
  await fill(
    "description",
    "В кабинете 305 не отображается принтер. Нужна помощь с подключением.",
  );
  await field("category_id").selectOption({
    label: "Периферийное оборудование",
  });
  await shot("create");
  await button("Создать заявку").click();
  const heading = page.getByRole("heading", { level: 1 });
  await expect(heading).toContainText("WD-");
  const ticket = page.url();
  const number = (await heading.innerText()).split(" ")[0];
  await button("Изменить").click();
  await fill("title", "Подключить принтер в кабинете 305");
  await button("Сохранить").click();
  await expect(heading).toContainText("кабинете 305");
  await logout();
  await login("tech1");
  await page.goto(ticket);
  await field("assignee_id").selectOption({ label: "Вера Лукина" });
  await field("status").selectOption("in_progress");
  await button("Сохранить").click();
  await expect(page.locator(".badge.in_progress")).toBeVisible();
  await fill("body", "Проверю подключение сегодня после обеда.");
  await button("Отправить").click();
  await expect(
    page.getByText("Проверю подключение сегодня после обеда."),
  ).toBeVisible();
  await page.reload();
  await expect(
    page.getByText("Проверю подключение сегодня после обеда."),
  ).toBeVisible();
  await shot("ticket");
  await link("Оборудование").click();
  await link("Добавить оборудование").click();
  await fill("inventory_number", "TEST-" + unique);
  await fill("name", "Тестовый монитор");
  await field("type").selectOption("monitor");
  await fill("specifications", "Диагональ=24 дюйма");
  await button("Добавить оборудование").click();
  await expect(page.getByText("24 дюйма")).toBeVisible();
  const asset = page.url();
  await logout();
  await login("admin");
  await expect(page.locator(".recharts-surface").first()).toBeVisible();
  await expect(page.locator(".line").first()).toBeVisible();
  await shot("dashboard");
  await link("Заявки").click();
  await expect(page.locator("tbody tr")).toHaveCount(10);
  await expect(
    page.locator("tbody").getByText("Вера Лукина").first(),
  ).toBeVisible();
  await shot("tickets");
  await button("Далее").click();
  await expect(page).toHaveURL(/page=2/);
  await page.getByLabel("Поиск").fill(number);
  await expect(page.locator("tbody tr")).toHaveCount(1);
  await link("Администрирование").click();
  await link("Пользователи").click();
  await expect(page.locator("tbody tr")).toHaveCount(10);
  await shot("admin");
  await page.getByLabel("Поиск").fill(email);
  await expect(page.locator("tbody tr")).toHaveCount(1);
  await button("Изменить").click();
  await field("role").selectOption("technician");
  await button("Сохранить").click();
  await expect(page.locator("tbody")).toContainText("Специалист");
  await page.goto(asset);
  page.on("dialog", (d) => d.accept());
  await button("Удалить").click();
  await expect(page).toHaveURL(/assets$/);
  await expect(page.locator("tbody tr")).toHaveCount(10);
  await shot("assets");
  await page.setViewportSize({ width: 768, height: 1024 });
  await page.goto("/dashboard");
  await expect(page.locator(".metrics")).toBeVisible();
  await expect(
    page.locator("body").evaluate((el) => el.scrollWidth),
  ).resolves.toBeLessThanOrEqual(768);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/tickets");
  await expect(page.locator("tbody tr")).toHaveCount(10);
  await expect(
    page.locator("body").evaluate((el) => el.scrollWidth),
  ).resolves.toBeLessThanOrEqual(390);
  await shot("mobile");
  await button("Меню").click();
  await link("Главная").click();
  await button("Сменить тему").click();
  await expect(page.locator(".dark")).toBeVisible();
  await page.goto(ticket);
  await button("Удалить").click();
  await expect(page).toHaveURL(/tickets$/);
  await page.goto("/swagger/");
  await expect(
    page.getByText("Workdesk", { exact: false }).first(),
  ).toBeVisible();
});
