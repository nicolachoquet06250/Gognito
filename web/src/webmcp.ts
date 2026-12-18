// Phase 7 : outils WebMCP de la console (SPEC-14, ADR-0014).
// Le catalogue vient du serveur (GET /_ui/api/outils) : exactement les
// mêmes outils que le serveur MCP. L'exécution passe par
// POST /_ui/api/outils/{nom} (même exécuteur côté Go), puis l'IHM se
// rafraîchit. Détection gracieuse : sans document.modelContext ni
// navigator.modelContext, on ne fait rien (aucune erreur console).

export interface DefinitionOutil {
  name: string
  description: string
  inputSchema: Record<string, unknown>
  annotations?: {
    readOnlyHint?: boolean
    destructiveHint?: boolean
    readOnly?: boolean
    consequential?: boolean
  }
}

interface ContexteModele {
  provideContext?: (contexte: { tools: unknown[] }) => unknown
  registerTool?: (outil: unknown) => unknown
}

function contexteModele(): ContexteModele | null {
  const doc = (globalThis as any).document
  if (doc?.modelContext) return doc.modelContext as ContexteModele
  const nav = (globalThis as any).navigator
  if (nav?.modelContext) return nav.modelContext as ContexteModele
  return null
}

export function webmcpDisponible(): boolean {
  return contexteModele() !== null
}

async function executerOutil(nom: string, args: Record<string, unknown>) {
  const reponse = await fetch(`/_ui/api/outils/${encodeURIComponent(nom)}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(args ?? {}),
  })
  const corps = await reponse.json().catch(() => ({}))
  if (!reponse.ok) {
    throw new Error(typeof corps?.erreur === 'string' ? corps.erreur : `Échec de l'outil ${nom}`)
  }
  // Rafraîchir l'IHM : App.vue écoute cet événement et recharge.
  globalThis.dispatchEvent?.(new Event('gognito:rafraichir'))
  return corps.resultat
}

export function outilWebMCP(definition: DefinitionOutil) {
  const lecture = definition.annotations?.readOnly ?? definition.annotations?.readOnlyHint ?? false
  return {
    name: definition.name,
    description: definition.description,
    inputSchema: definition.inputSchema,
    annotations: {
      // Format WebMCP actuel (Chrome) + alias anciens navigateurs.
      readOnlyHint: lecture,
      consequentialHint: !lecture,
      readOnly: lecture,
      consequential: !lecture,
    },
    execute: (args: Record<string, unknown>) => executerOutil(definition.name, args ?? {}),
  }
}

// Enregistre tout le catalogue. Renvoie le nombre d'outils enregistrés
// (0 si WebMCP absent ou catalogue injoignable — jamais d'exception).
export async function enregistrerOutilsWebMCP(): Promise<number> {
  const contexte = contexteModele()
  if (!contexte) return 0
  try {
    const reponse = await fetch('/_ui/api/outils')
    if (!reponse.ok) return 0
    const corps = await reponse.json()
    const definitions: DefinitionOutil[] = corps.outils ?? []
    const outils = definitions.map(outilWebMCP)
    // registerTool d'abord : Chrome y préserve les annotations
    // readOnly/consequential (provideContext les perd, vérifié 2026-12-18).
    if (typeof contexte.registerTool === 'function') {
      for (const outil of outils) {
        await contexte.registerTool(outil)
      }
    } else if (typeof contexte.provideContext === 'function') {
      await contexte.provideContext({ tools: outils })
    } else {
      return 0
    }
    return outils.length
  } catch {
    return 0
  }
}
