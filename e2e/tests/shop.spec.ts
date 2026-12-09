import { test, expect, type Page, type Route } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";
import { createHmac } from "node:crypto";
import { readFileSync, mkdirSync } from "node:fs";
import path from "node:path";

const secret = "sk_test_e2e";
const shots = path.join(process.cwd(), "shots");
mkdirSync(shots, { recursive: true });

function email(page: Page, label: string) {
  return `${label}-${test.info().project.name}@example.com`;
}

function outsideNoise(text: string, url = "") {
  const blob = `${text} ${url}`;
  return /paystack|integrity|favicon|Unexpected token/i.test(blob);
}

async function quiet(page: Page) {
  const errors: string[] = [];
  page.on("pageerror", (err) => {
    const text = String(err);
    if (!outsideNoise(text, page.url())) errors.push(text);
  });
  page.on("console", (msg) => {
    if (msg.type() !== "error") return;
    const text = msg.text();
    if (!outsideNoise(text, msg.location().url)) errors.push(text);
  });
  return errors;
}

async function axe(page: Page) {
  const results = await new AxeBuilder({ page }).disableRules(["color-contrast"]).analyze();
  expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([]);
}

async function shot(page: Page, name: string) {
  const project = test.info().project.name;
  if (!name.startsWith(project === "mobile" ? "mobile" : "desktop")) return;
  await page.screenshot({ path: path.join(shots, `${name}.jpg`), type: "jpeg", quality: 68, fullPage: false });
}

function bag(page: Page) {
  return page.locator("[data-cart]:visible");
}

async function tap(locator: ReturnType<Page["locator"]>) {
  await locator.evaluate((el: HTMLElement) => el.click());
}

async function addMile(page: Page, size = "M") {
  const mobile = test.info().project.name === "mobile";
  if (mobile) {
    await tap(page.locator(".hang").first());
    await expect(page.locator("[data-sheet]")).toBeVisible();
    await page.locator(`[data-sheet-sizes] [data-size="${size}"]`).click();
    await page.locator("[data-sheet-add]").click();
    await expect(page.locator("[data-sheet-add]")).toContainText(/Added/i);
  } else {
    await page.locator(`[data-detail-sizes] [data-size="${size}"]`).click();
    await page.locator("[data-detail-add]").click();
    await expect(page.locator("[data-add-label]")).toContainText(/Added/i);
  }
}

async function pay(page: Page) {
  const stubCheckout = (route: Route) => {
    if (route.request().isNavigationRequest()) {
      return route.fulfill({
        status: 200,
        contentType: "text/html; charset=utf-8",
        body: "<!doctype html><html><head><title>Paystack test</title></head><body>Paystack test</body></html>",
      });
    }
    return route.fulfill({ status: 204, body: "" });
  };
  await page.context().route("https://*.paystack.com/**", stubCheckout);
  await page.context().route("https://*.paystack.co/**", stubCheckout);
  await Promise.all([
    page.waitForURL(/checkout\.paystack\.com/),
    page.getByRole("button", { name: /^Pay/ }).click(),
  ]);
  const last = await (await page.request.get("http://127.0.0.1:9099/last")).json();
  const body = JSON.stringify({
    event: "charge.success",
    data: { reference: last.reference, status: "success", amount: last.amount, currency: "NGN" },
  });
  const signature = createHmac("sha512", secret).update(body).digest("hex");
  const res = await page.request.post("/paystack/webhook", {
    data: body,
    headers: { "content-type": "application/json", "x-paystack-signature": signature },
  });
  expect(res.ok()).toBeTruthy();
  await page.goto("/orders/" + last.reference);
  await expect(page.getByRole("heading", { name: /payment confirmed/i })).toBeVisible();
  return last.reference as string;
}

test.describe.configure({ mode: "serial" });

test("browse, size, bag, discount and free delivery", async ({ page }) => {
  const errors = await quiet(page);
  const mobile = test.info().project.name === "mobile";
  await page.goto("/");
  await expect(page).toHaveTitle(/STORE NAME/);
  if (mobile) {
    await expect(page.locator(".hang").first()).toBeVisible();
    await shot(page, "mobile-rail");
    await tap(page.locator(".hang").first());
    await expect(page.locator("#sheet-name")).toContainText("Mile Hoodie");
    await page.waitForFunction(() => {
      const el = document.querySelector("[data-sheet]");
      if (!el) return false;
      const y = new DOMMatrix(getComputedStyle(el).transform).m42;
      return Math.abs(y) < 12;
    });
    await shot(page, "mobile-quick-view");
  } else {
    await expect(page.locator(".piece").first()).toBeVisible();
    const hung = await page.locator(".piece").count();
    await expect(page.locator("[data-detail-count]")).toHaveText(`01 / ${String(hung).padStart(2, "0")}`);
    await shot(page, "desktop-rack");
  }
  await addMile(page, "M");
  if (await page.locator("[data-open-cart]").isVisible()) await page.locator("[data-open-cart]").click();
  else if (!(await page.locator("[data-drawer]").isVisible())) await bag(page).click();
  await expect(page.locator("[data-drawer]")).toBeVisible();
  await page.locator("[data-drawer] [data-qty='2']").click();
  await expect(page.locator("[data-drawer]")).toContainText("2");
  await page.locator("#code").fill("MILE10");
  await page.locator("[data-code-form] button").click();
  await expect(page.locator("[data-estimated]")).toContainText("160,200");
  if (mobile) await shot(page, "mobile-cart");
  await page.goto("/checkout");
  await expect(page.locator("[data-shipping]")).toContainText("₦0.00");
  if (mobile) {
    const client = await page.context().newCDPSession(page);
    await client.send("Emulation.setCPUThrottlingRate", { rate: 4 });
    await page.goto("/");
    await tap(page.locator(".hang").first());
    await expect(page.locator("#sheet-name")).toBeVisible();
    await client.send("Emulation.setCPUThrottlingRate", { rate: 1 });
  }
  expect(errors).toEqual([]);
});

test("register, login errors, reset, and account", async ({ page }) => {
  const errors = await quiet(page);
  const addr = email(page, "ada");
  await page.goto("/");
  await addMile(page, "L");
  await page.goto("/register");
  if (test.info().project.name === "mobile") await shot(page, "mobile-register");
  await page.locator('input[name="name"]').fill("Ada Okonkwo");
  await page.locator('input[name="email"]').fill(addr);
  await page.locator('input[name="phone"]').fill("08031234567");
  await page.locator('input[name="password"]').fill("correct-horse");
  await page.locator('input[name="password_confirmation"]').fill("correct-horse");
  await page.getByRole("button", { name: "Register" }).click();
  await expect(page.getByRole("heading", { name: "Ada Okonkwo" })).toBeVisible();
  await bag(page).click();
  await expect(page.locator("[data-drawer]")).toContainText("Mile Hoodie");
  await page.locator("[data-drawer-close]").click();
  await page.getByRole("button", { name: "Log out" }).click();
  await page.goto("/login");
  await page.locator('input[name="email"]').fill(addr);
  await page.locator('input[name="password"]').fill("wrong-password");
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.locator("body")).toContainText(/do not match|credentials/i);
  await page.goto("/forgot-password");
  await page.locator('input[name="email"]').fill(addr);
  await page.getByRole("button", { name: "Send reset link" }).click();
  await expect(page.locator("body")).toContainText(/reset link/i);
  await expect.poll(() => readFileSync(path.join(process.cwd(), "server.log"), "utf8")).toContain("password reset link:");
  const log = readFileSync(path.join(process.cwd(), "server.log"), "utf8");
  const link = log.split("password reset link:").pop()!.trim().split(/\s/)[0];
  await page.goto(link);
  await page.locator('input[name="password"]').fill("newer-horse");
  await page.locator('input[name="password_confirmation"]').fill("newer-horse");
  await page.getByRole("button", { name: "Save password" }).click();
  await page.locator('input[name="email"]').fill(addr);
  await page.locator('input[name="password"]').fill("newer-horse");
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByRole("heading", { name: "Ada Okonkwo" })).toBeVisible();
  await page.locator('input[name="city"]').fill("Port Harcourt");
  await page.locator('select[name="state"]').selectOption("Rivers");
  await page.locator('textarea[name="address"]').fill("14 Creek Road");
  await page.getByRole("button", { name: "Save address" }).click();
  await expect(page.locator("body")).toContainText("Address saved");
  await expect(page.locator("body")).toContainText("No orders yet");
  if (test.info().project.name === "mobile") await shot(page, "mobile-account");
  else await shot(page, "desktop-account");
  expect(errors).toEqual([]);
});

test("guest and logged-in checkout via signed webhook", async ({ page }) => {
  const errors = await quiet(page);
  const guest = email(page, "guest");
  await page.goto("/account");
  if (await page.getByRole("button", { name: "Log out" }).isVisible().catch(() => false)) {
    await page.getByRole("button", { name: "Log out" }).click();
  }
  await page.goto("/");
  await addMile(page, "M");
  await page.goto("/checkout");
  await page.locator('input[name="name"]').fill("Guest Buyer");
  await page.locator('input[name="phone"]').fill("08030000000");
  await page.locator('input[name="email"]').fill(guest);
  await page.locator('textarea[name="address"]').fill("1 Market Road");
  await page.locator('select[name="state"]').selectOption("Lagos");
  await page.locator('input[name="city"]').fill("Lagos");
  const guestRef = await pay(page);
  await page.goto("/login");
  await page.locator('input[name="email"]').fill(email(page, "ada"));
  await page.locator('input[name="password"]').fill("newer-horse");
  await page.getByRole("button", { name: "Log in" }).click();
  await page.goto("/");
  await addMile(page, "XL");
  await page.goto("/checkout");
  await expect(page.locator('input[name="email"]')).toHaveValue(email(page, "ada"));
  await page.locator('textarea[name="address"]').fill("14 Creek Road");
  await page.locator('select[name="state"]').selectOption("Rivers");
  await page.locator('input[name="city"]').fill("Port Harcourt");
  const memberRef = await pay(page);
  await page.goto("/account");
  await expect(page.locator("body")).toContainText(memberRef);
  await page.goto("/admin/login");
  await page.locator('input[name="password"]').fill("changeme");
  await page.getByRole("button", { name: "Enter" }).click();
  await page.goto("/admin/orders");
  await expect(page.locator("body")).toContainText(guestRef);
  await expect(page.locator("body")).toContainText(memberRef);
  expect(errors).toEqual([]);
});

test("admin product create, edit, and out-of-stock size", async ({ page }) => {
  const errors = await quiet(page);
  const name = `Pier Test ${test.info().project.name}`;
  await page.goto("/admin/login");
  await page.locator('input[name="password"]').fill("changeme");
  await page.getByRole("button", { name: "Enter" }).click();
  await page.goto("/admin/products/create");
  await page.locator('input[name="name"]').fill(name);
  await page.locator('select[name="category"]').selectOption("polo");
  await page.locator('input[name="color_name"]').fill("Stone");
  await page.locator('input[name="price"]').fill("39000");
  await page.locator('input[name="stock_s"]').fill("2");
  await page.locator('input[name="stock_m"]').fill("0");
  await page.locator('input[name="stock_l"]').fill("3");
  await page.locator('input[name="stock_xl"]').fill("1");
  await page.locator('input[name="front"]').setInputFiles({
    name: "front.png",
    mimeType: "image/png",
    buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64"),
  });
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.locator("body")).toContainText(name);
  await page.getByRole("link", { name: "Edit" }).last().click();
  await page.locator('input[name="price"]').fill("41000");
  await page.locator('input[name="stock_m"]').fill("4");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.locator("body")).toContainText("Product updated");
  await page.goto("/");
  if (test.info().project.name === "mobile") {
  }
  await page.goto("/admin/products");
  const row = page.locator("tr", { hasText: "Mile Hoodie" });
  await row.getByRole("link", { name: "Edit" }).click();
  await page.locator('input[name="stock_s"]').fill("0");
  await page.getByRole("button", { name: "Save" }).click();
  await page.goto("/");
  if (test.info().project.name === "mobile") {
    await tap(page.locator(".hang").first());
    await expect(page.locator("[data-sheet-sizes] [data-size='S']")).toBeDisabled();
  } else {
    await expect(page.locator("[data-detail-sizes] [data-size='S']")).toBeDisabled();
  }
  await page.goto("/admin/products");
  await page.locator("tr", { hasText: "Mile Hoodie" }).getByRole("link", { name: "Edit" }).click();
  await page.locator('input[name="stock_s"]').fill("6");
  await page.getByRole("button", { name: "Save" }).click();
  expect(errors).toEqual([]);
});

test("newsletter, missing page, reduced motion, and accessibility", async ({ page }) => {
  const errors = await quiet(page);
  await page.goto("/");
  if (test.info().project.name === "desktop") {
    await page.locator("#letters").scrollIntoViewIfNeeded();
    await page.evaluate(() => {
      const el = document.querySelector("#letters");
      if (!el) return;
      const travel = el.offsetHeight - window.innerHeight;
      window.scrollTo(0, el.offsetTop + Math.max(0, travel) * 0.96);
    });
    await page.waitForTimeout(400);
    await shot(page, "desktop-letters-open");
    await page.locator("#grid").scrollIntoViewIfNeeded();
    await shot(page, "desktop-grid");
  }
  const notesEmail = email(page, "notes");
  const field = page.locator(test.info().project.name === "mobile" ? "#email-mobile" : "#email");
  await field.scrollIntoViewIfNeeded();
  await field.fill(notesEmail);
  await field.locator("xpath=ancestor::form").locator('button[type="submit"]').click();
  await expect(page.locator("body")).toContainText(/list|write|season/i);
  const missing = await page.goto("/not-a-real-page");
  expect(missing?.status()).toBe(404);
  await expect(page.locator("body")).toContainText(/not found/i);
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-motion", "reduce");
  await page.goto("/login");
  await axe(page);
  await page.goto("/");
  await axe(page);
  expect(errors.filter((e) => !/favicon|404/i.test(e))).toEqual([]);
});
