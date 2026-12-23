import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";
import vue from "@astrojs/vue";

export default defineConfig({
  site: "https://nicolachoquet06250.github.io",
  integrations: [vue(), sitemap()],
  base: process.env.BASE_PATH || "/",
});
