import { it, expect, vi } from "vitest";
import { can, loginSchema, registration, api } from "./api";
it("requires valid registration and bounds bcrypt input", () => {
  const credentials = {
    email: "name@example.com",
    password: "long test phrase",
  };
  expect(loginSchema.safeParse(credentials).success).toBe(true);
  expect(registration.safeParse(credentials).success).toBe(false);
  const person = { ...credentials, first_name: "Антон", last_name: "Лукин" };
  expect(registration.safeParse(person).success).toBe(true);
  expect(
    registration.safeParse({ ...person, password: "я".repeat(37) }).success,
  ).toBe(false);
  expect(loginSchema.safeParse({ ...credentials, email: "bad" }).success).toBe(
    false,
  );
});
it("guards admin, staff and creation routes", () => {
  expect(can("employee", "/assets/new")).toBe(false);
  expect(can("technician", "/admin/users")).toBe(false);
  expect(can("admin", "/admin/audit")).toBe(true);
});
it("preserves server error status and message", async () => {
  vi.stubGlobal("fetch", async () =>
    Response.json({ error: { message: "Доступ закрыт" } }, { status: 403 }),
  );
  await expect(api("/admin")).rejects.toMatchObject({
    status: 403,
    message: "Доступ закрыт",
  });
  vi.unstubAllGlobals();
});
