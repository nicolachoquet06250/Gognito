import { test, expect } from "@playwright/test";

const repo = "https://github.com/nicolachoquet06250/Gognito";
const commands = {
  Docker:
    "docker run --rm -p 127.0.0.1:9229:9229 ghcr.io/nicolachoquet06250/gognito:latest",
  Binaire: "./gognito",
  Sources:
    "git clone " +
    repo +
    ".git\ncd Gognito\nbash scripts/build.sh\n./bin/gognito",
};

for (const width of [320, 390, 768, 820, 1024, 1440]) {
  test(
    "navigation et copie des trois commandes à " + width + " px",
    async ({ page }) => {
      const errors: string[] = [];
      page.on("pageerror", (error) => errors.push(error.message));
      page.on("response", (response) => {
        if (response.status() >= 400) errors.push(response.url());
      });
      await page.setViewportSize({ width, height: 844 });
      await page.goto("./");
      await page.evaluate(() => document.fonts.ready);
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(
        "Amazon Cognito en local.",
        { useInnerText: true },
      );
      await expect(page.locator("nav img")).toHaveJSProperty("complete", true);
      expect(
        await page
          .locator("nav img")
          .evaluate((img) => (img as HTMLImageElement).naturalWidth),
      ).toBeGreaterThan(0);
      await expect(page.locator(".stack image")).toHaveAttribute(
        "href",
        new URL("logo.png", page.url()).pathname,
      );
      await expect(page.locator("nav a.github")).toHaveAttribute("href", repo);
      await expect(page.locator("article")).toHaveCount(6);
      await page.getByRole("link", { name: "Démarrer" }).click();
      await expect(page).toHaveURL(/#installation$/);
      await expect(page.locator("astro-island")).not.toHaveAttribute("ssr", "");
      await expect(page.locator("code")).toHaveText(commands.Docker);
      for (const mode of ["Binaire", "Sources", "Docker"] as const) {
        const button = page.getByRole("button", { name: mode });
        await button.click();
        await expect(button).toHaveAttribute("aria-pressed", "true");
        await expect(page.locator("code")).toHaveText(commands[mode], {
          useInnerText: true,
        });
        expect(
          await page.evaluate(() => document.documentElement.scrollWidth),
        ).toBe(width);
        await page.getByRole("button", { name: "Copier la commande" }).click();
        await expect(page.locator("output")).toHaveText("Copié !");
        expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
          commands[mode],
        );
      }
      await page.locator("footer a[href='#haut']").click();
      await expect(page).toHaveURL(/#haut$/);
      expect(errors).toEqual([]);
    },
  );
}

test("refus du presse-papiers et navigation au clavier", async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "clipboard", {
      value: {
        writeText: async () => {
          throw new DOMException("Refus", "NotAllowedError");
        },
      },
    });
  });
  await page.goto("./");
  await page.getByRole("link", { name: "Fonctionnalités" }).click();
  await expect(page).toHaveURL(/#fonctions$/);
  await expect(page.locator("astro-island")).not.toHaveAttribute("ssr", "");
  await page.getByRole("button", { name: "Copier la commande" }).press("Enter");
  await expect(page.locator("output")).toContainText("Copie impossible");
  await page.getByRole("button", { name: "Binaire" }).press("Space");
  await expect(page.locator("output")).toBeEmpty();
  await expect(page.getByRole("link", { name: /Téléchargez/ })).toHaveAttribute(
    "href",
    repo + "/releases/latest",
  );
});

for (const width of [320, 1440]) {
  test("guide et références internes à " + width + " px", async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await page.goto("./");
    const home = page.url();
    const guide = new URL("guide-integration/", home).href;
    const links = page.locator("a").filter({ hasText: "Documentation" });
    await expect(links).toHaveCount(2);
    for (const link of await links.all()) {
      await expect(link).toHaveAttribute("href", new URL(guide).pathname);
    }
    await page.getByRole("link", { name: "Guide d’intégration" }).click();
    await expect(page).toHaveURL(guide);
    await expect(page.locator("h1")).toHaveText("Guide d’intégration");
    await expect(page.locator(".summary a")).toHaveCount(5);
    await page.getByRole("link", { name: /Vérifier les parcours/ }).click();
    await expect(page.locator("h2:target")).toBeInViewport();
    await expect(page.locator("article ol > li")).toHaveCount(14);
    for (const route of ["guide-integration", "docker", "api"]) {
      if (route !== "guide-integration") {
        await page.locator('article a[href="../' + route + '/"]').click();
        await expect(page).toHaveURL(new URL(route + "/", home).href);
      }
      await page.evaluate(() => document.fonts.ready);
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth),
      ).toBe(width);
      expect(
        await page.evaluate(() =>
          Array.from(document.links)
            .filter(
              (link) =>
                link.origin !== location.origin ||
                (link.hash &&
                  !document.getElementById(
                    decodeURIComponent(link.hash.slice(1)),
                  )),
            )
            .map((link) => link.href),
        ),
      ).toEqual([]);
      if (route !== "guide-integration")
        await page
          .getByRole("link", { name: "Intégration", exact: true })
          .click();
    }
    await page.getByRole("link", { name: "← Accueil" }).click();
    await expect(page).toHaveURL(home);
  });
}
