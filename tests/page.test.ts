import { experimental_AstroContainer as AstroContainer } from "astro/container";
import vue from "@astrojs/vue/server.js";
import { expect, it } from "vitest";
import Page from "../src/pages/index.astro";

it("rend la page Astro avec les logos, les fonctionnalités et la commande sans JavaScript", async () => {
  const container = await AstroContainer.create();
  container.addServerRenderer({ renderer: vue });
  container.addClientRenderer({
    name: "@astrojs/vue",
    entrypoint: "@astrojs/vue/client.js",
  });
  const html = await container.renderToString(Page);
  expect(html).toContain("logo-horizontal.png");
  expect(html).toContain('href="/logo.png"');
  expect(html).toContain("docker run --rm");
  expect(html.match(/<article\b/g)).toHaveLength(6);
  expect(html).toContain("Déclencheurs locaux");
});
