import { test, expect } from "@playwright/test";

const light = "rgb(255, 255, 255)";
const dark = "rgb(17, 14, 28)";

test("le mode système par défaut suit le thème de l’appareil en direct", async ({
  page,
}) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto("./");
  await expect(
    page.getByRole("radiogroup", { name: "Thème" }).getByRole("radio"),
  ).toHaveCount(3);
  const system = page.getByRole("radio", { name: "Système" });
  await expect(system).toBeChecked();
  await expect(page.locator("body")).toHaveCSS("background-color", dark);
  await page.emulateMedia({ colorScheme: "light" });
  await expect(page.locator("body")).toHaveCSS("background-color", light);
  await expect(system).toBeChecked();
});

test("le choix explicite persiste entre les pages et après rechargement", async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("./");
  const option = (name: string) => page.getByRole("radio", { name });
  const stored = () =>
    page.evaluate(() => localStorage.getItem("gognito.theme"));
  await option("Sombre").check();
  expect(await stored()).toBe("dark");
  await page.reload();
  await expect(option("Sombre")).toBeChecked();
  await expect(page.locator("body")).toHaveCSS("background-color", dark);
  await page.getByRole("link", { name: "Guide d’intégration" }).click();
  await expect(option("Sombre")).toBeChecked();
  await expect(page.locator("body")).toHaveCSS("background-color", dark);
  await option("Clair").check();
  expect(await stored()).toBe("light");
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto("./docker/");
  await expect(option("Clair")).toBeChecked();
  await expect(page.locator("body")).toHaveCSS("background-color", light);
  await option("Clair").press("ArrowRight");
  await expect(option("Système")).toBeChecked();
  expect(await stored()).toBe("system");
  await page.goto("./api/");
  await expect(option("Système")).toBeChecked();
  await expect(page.locator("body")).toHaveCSS("background-color", dark);
});

test("une préférence inconnue revient au mode système", async ({ page }) => {
  await page.addInitScript(() =>
    localStorage.setItem("gognito.theme", "inconnu"),
  );
  await page.goto("./");
  await expect(page.getByRole("radio", { name: "Système" })).toBeChecked();
});

test("le sélecteur reste utilisable quand le stockage est bloqué", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.addInitScript(() =>
    Object.defineProperty(window, "localStorage", {
      get() {
        throw new DOMException("Accès refusé", "SecurityError");
      },
    }),
  );
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("./");
  await expect(page.getByRole("radio", { name: "Système" })).toBeChecked();
  await page.getByRole("radio", { name: "Sombre" }).check();
  await expect(page.locator("body")).toHaveCSS("background-color", dark);
  expect(errors).toEqual([]);
});
