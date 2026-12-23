import { ref } from "vue";

export function useClipboard() {
  const status = ref("");
  let timeout: ReturnType<typeof setTimeout>;
  let request = 0;

  function reset() {
    request++;
    clearTimeout(timeout);
    status.value = "";
  }

  async function copy(command: string) {
    reset();
    const current = request;
    let message: string;
    try {
      await navigator.clipboard.writeText(command);
      message = "Copié !";
    } catch {
      message = "Copie impossible, sélectionnez la commande.";
    }
    // Une opération plus récente ou un changement d’onglet invalide la réponse.
    if (current !== request) return;
    status.value = message;
    timeout = setTimeout(reset, 3000);
  }

  return { status, copy, reset };
}
