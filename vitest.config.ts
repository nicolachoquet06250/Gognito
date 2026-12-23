import { getViteConfig } from "astro/config";
import "vitest/config";

export default getViteConfig({
  test: {
    include: ["tests/*.test.ts"],
    coverage: {
      provider: "v8",
      include: ["src/**/*.{js,ts,vue,astro}"],
      reporter: ["text", "html", "json-summary"],
      thresholds: { 100: true, perFile: true },
    },
  },
});
