// @vitest-environment jsdom
import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import Installer from "../src/components/Installer.vue";

enableAutoUnmount(afterEach);
afterEach(() => vi.unstubAllGlobals());

it("affiche les instructions associées au seul mode sélectionné", async () => {
  const wrapper = mount(Installer);
  const buttons = wrapper.findAll(".bar button");
  expect(buttons.map((b) => b.text())).toEqual([
    "Docker",
    "Binaire",
    "Sources",
  ]);
  for (const [index, command, hint] of [
    [0, "docker run --rm", "localhost:9229/ui/"],
    [1, "./gognito", "Windows"],
    [2, "bash scripts/build.sh", "Node.js 24"],
  ] as const) {
    await buttons[index].trigger("click");
    expect(wrapper.findAll('[aria-pressed="true"]')).toHaveLength(1);
    expect(buttons[index].attributes("aria-pressed")).toBe("true");
    expect(wrapper.get("code").text()).toContain(command);
    expect(wrapper.get(".hint").text()).toContain(hint);
  }
  expect(wrapper.findAll("code span")).toHaveLength(4);
  expect(wrapper.text()).not.toContain("Windows");
});

it("signale un refus, permet de réessayer et efface le résultat en changeant de mode", async () => {
  const writeText = vi
    .fn()
    .mockRejectedValueOnce(new Error("refus"))
    .mockResolvedValue(undefined);
  vi.stubGlobal("navigator", { clipboard: { writeText } });
  const wrapper = mount(Installer);
  const copy = wrapper.get('[aria-label="Copier la commande"]');
  await copy.trigger("click");
  await flushPromises();
  expect(wrapper.get("output").text()).toContain("Copie impossible");
  await copy.trigger("click");
  await flushPromises();
  expect(writeText).toHaveBeenLastCalledWith(wrapper.get("code").text());
  expect(wrapper.get("output").text()).toBe("Copié !");
  await wrapper.get(".bar button:nth-child(2)").trigger("click");
  expect(wrapper.get("output").text()).toBe("");
});
