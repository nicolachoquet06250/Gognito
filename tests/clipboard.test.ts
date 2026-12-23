import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useClipboard } from "../src/useClipboard";

const writeText = vi.fn<(text: string) => Promise<void>>();

beforeEach(() => {
  vi.useFakeTimers();
  writeText.mockReset().mockResolvedValue(undefined);
  vi.stubGlobal("navigator", { clipboard: { writeText } });
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("copie le texte exact et renouvelle les trois secondes de confirmation", async () => {
  const { copy, status } = useClipboard();
  await copy("cd Gognito\n./bin/gognito");
  expect(writeText).toHaveBeenCalledWith("cd Gognito\n./bin/gognito");
  vi.advanceTimersByTime(2000);
  await copy("./gognito");
  vi.advanceTimersByTime(2999);
  expect(status.value).toBe("Copié !");
  vi.advanceTimersByTime(1);
  expect(status.value).toBe("");
});

it("propose la copie manuelle si l’API du navigateur est absente", async () => {
  vi.stubGlobal("navigator", {});
  const { copy, status } = useClipboard();
  await copy("test");
  expect(status.value).toMatch(/sélectionnez la commande/);
});

it("ignore une réponse tardive après un changement de commande", async () => {
  const { copy, status, reset } = useClipboard();
  const pending = copy("ancienne");
  reset();
  await pending;
  expect(status.value).toBe("");
  expect(vi.getTimerCount()).toBe(0);
});
