import type { APIContext } from "astro";

export function GET({ site }: Pick<APIContext, "site">) {
  const base = import.meta.env.BASE_URL.replace(/\/$/, "") + "/";
  const sitemap = new URL(base + "sitemap-index.xml", site);
  return new Response(`User-agent: *\nAllow: /\n\nSitemap: ${sitemap.href}\n`, {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
}
