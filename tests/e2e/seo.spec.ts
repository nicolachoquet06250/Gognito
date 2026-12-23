import { test, expect } from "@playwright/test";

test("les quatre pages partagent leur URL canonique avec le sitemap et Open Graph", async ({
  page,
  request,
  baseURL,
}) => {
  const root = new URL(
    new URL(baseURL!).pathname,
    "https://nicolachoquet06250.github.io",
  );
  const index = new URL("sitemap-index.xml", root).href;
  const robots = await request.get("robots.txt");
  expect(await robots.text()).toContain("Sitemap: " + index);
  const manifest = await request.get("site.webmanifest");
  expect(await manifest.json()).toMatchObject({
    short_name: "Gognito",
    start_url: "./",
  });
  const sitemap = await request.get("sitemap-index.xml");
  expect(await sitemap.text()).toContain(new URL("sitemap-0.xml", root).href);
  const xml = await (await request.get("sitemap-0.xml")).text();
  const images = new Set<string>();
  for (const route of ["./", "guide-integration/", "docker/", "api/"]) {
    const url = new URL(route, root).href;
    expect(xml).toContain("<loc>" + url + "</loc>");
    await page.goto(route);
    await expect(page.locator('link[rel="canonical"]')).toHaveAttribute(
      "href",
      url,
    );
    await expect(page.locator('link[rel="sitemap"]')).toHaveAttribute(
      "href",
      index,
    );
    const meta = (key: string) => page.locator(`meta[property="og:${key}"]`);
    await expect(meta("url")).toHaveAttribute("content", url);
    await expect(meta("title")).toHaveAttribute("content", await page.title());
    await expect(meta("description")).toHaveAttribute(
      "content",
      (await page
        .locator('meta[name="description"]')
        .getAttribute("content")) || "",
    );
    const image = new URL((await meta("image").getAttribute("content"))!);
    expect(image.href.startsWith(root.href + "og/")).toBe(true);
    images.add(image.href);
    await expect(page.locator('meta[name="twitter:image"]')).toHaveAttribute(
      "content",
      image.href,
    );
    const png = await request.get(image.pathname);
    expect(png.headers()["content-type"]).toContain("image/png");
    const bytes = await png.body();
    expect([bytes.readUInt32BE(16), bytes.readUInt32BE(20)]).toEqual([
      1200, 630,
    ]);
    const json = JSON.parse(
      await page.locator('script[type="application/ld+json"]').innerText(),
    );
    expect(json["@graph"]).toContainEqual(
      expect.objectContaining({ url, image: image.href }),
    );
  }
  expect(images.size).toBe(4);
});
