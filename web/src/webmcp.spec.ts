// Tests WebMCP phase 7 : enregistrement via document.modelContext
// (provideContext et registerTool), repli navigator, absence gracieuse,
// exécution via l'API interne + événement de rafraîchissement.
import { afterEach, describe, expect, it, vi } from 'vitest'
import { enregistrerOutilsWebMCP, outilWebMCP, webmcpDisponible } from './webmcp'

const catalogue = {
  outils: [
    {
      name: 'annuaires_lister', description: 'Liste les annuaires',
      inputSchema: { type: 'object', properties: {} },
      annotations: { readOnlyHint: true, readOnly: true, consequential: false },
    },
    {
      name: 'annuaire_supprimer', description: 'Supprime un annuaire',
      inputSchema: { type: 'object', properties: { poolId: { type: 'string' } }, required: ['poolId'] },
      annotations: { destructiveHint: true, readOnly: false, consequential: true },
    },
  ],
}

function installerFetch() {
  const appels: { url: string; method: string; body: any }[] = []
  vi.stubGlobal('fetch', vi.fn(async (url: string, options: any = {}) => {
    appels.push({ url, method: options.method ?? 'GET', body: options.body ? JSON.parse(options.body) : undefined })
    if (url === '/_ui/api/outils') {
      return { ok: true, status: 200, json: async () => catalogue }
    }
    return { ok: true, status: 200, json: async () => ({ resultat: { ok: true } }) }
  }))
  return appels
}

afterEach(() => {
  delete (document as any).modelContext
  delete (navigator as any).modelContext
  vi.unstubAllGlobals()
})

describe('WebMCP', () => {
  it('absent : aucun enregistrement, aucune erreur', async () => {
    installerFetch()
    expect(webmcpDisponible()).toBe(false)
    await expect(enregistrerOutilsWebMCP()).resolves.toBe(0)
  })

  it('document.modelContext.provideContext reçoit tout le catalogue', async () => {
    installerFetch()
    const provideContext = vi.fn()
    ;(document as any).modelContext = { provideContext }
    await expect(enregistrerOutilsWebMCP()).resolves.toBe(2)
    const outils = provideContext.mock.calls[0][0].tools
    expect(outils.map((o: any) => o.name)).toEqual(['annuaires_lister', 'annuaire_supprimer'])
    expect(outils[0].annotations).toEqual({ readOnlyHint: true, consequentialHint: false, readOnly: true, consequential: false })
    expect(outils[1].annotations).toEqual({ readOnlyHint: false, consequentialHint: true, readOnly: false, consequential: true })
    expect(outils[1].inputSchema.required).toEqual(['poolId'])
  })

  it('repli registerTool un par un, puis navigator.modelContext', async () => {
    installerFetch()
    const registerTool = vi.fn()
    ;(navigator as any).modelContext = { registerTool }
    await expect(enregistrerOutilsWebMCP()).resolves.toBe(2)
    expect(registerTool).toHaveBeenCalledTimes(2)
  })

  it('execute appelle l’API interne et rafraîchit l’IHM', async () => {
    const appels = installerFetch()
    const rafraichissements: string[] = []
    const ecoute = () => rafraichissements.push('oui')
    window.addEventListener('gognito:rafraichir', ecoute)
    try {
      const outil = outilWebMCP(catalogue.outils[1] as any)
      await expect(outil.execute({ poolId: 'eu-west-3_Test' })).resolves.toEqual({ ok: true })
    } finally {
      window.removeEventListener('gognito:rafraichir', ecoute)
    }
    expect(appels).toContainEqual({
      url: '/_ui/api/outils/annuaire_supprimer', method: 'POST', body: { poolId: 'eu-west-3_Test' },
    })
    expect(rafraichissements).toEqual(['oui'])
  })

  it('catalogue injoignable : silencieux', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => { throw new Error('réseau') }))
    ;(document as any).modelContext = { provideContext: vi.fn() }
    await expect(enregistrerOutilsWebMCP()).resolves.toBe(0)
  })
})
