import { experimental_AstroContainer as AstroContainer } from "astro/container";
import vue from "@astrojs/vue/server.js";
import { expect, it } from "vitest";
import Page from "../src/pages/index.astro";

it("rend la page Astro avec les logos, les fonctionnalités et la commande sans JavaScript", async () => {
  const container = await AstroContainer.create({
    astroConfig: { site: "https://nicolachoquet06250.github.io" },
  });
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

it("construit le sommaire du guide à partir des sections de niveau 2", async () => {
  const { default: Guide } = await import("../src/layouts/Guide.astro");
  const container = await AstroContainer.create({
    astroConfig: { site: "https://nicolachoquet06250.github.io" },
  });
  container.addServerRenderer({ renderer: vue });
  const html = await container.renderToString(Guide, {
    request: new Request(
      "https://nicolachoquet06250.github.io/guide-integration/",
    ),
    props: {
      frontmatter: {
        title: "Guide d’intégration",
        description: "Configuration locale",
      },
      headings: [
        { depth: 2, slug: "lancement", text: "Lancement" },
        { depth: 3, slug: "binaire", text: "Binaire" },
      ],
    },
    slots: { default: "Contenu du guide" },
  });
  expect(html).toContain('href="#lancement"');
  expect(html).not.toContain('href="#binaire"');
  expect(html).toContain("Contenu du guide");
  expect(html).not.toContain("github.com");
});

it("annonce le sitemap public dans robots.txt", async () => {
  const { GET } = await import("../src/pages/robots.txt");
  const site = new URL("https://nicolachoquet06250.github.io");
  const response = GET({ site });
  expect(await response.text()).toContain(
    "Sitemap: https://nicolachoquet06250.github.io/sitemap-index.xml",
  );
});
