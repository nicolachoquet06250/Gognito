// Tests IHM phase 5 (P2-L5-F01-T4, P2-L5-F02-T4) : parcours de
// création/suppression de pool, confirmations destructives (nom à
// retaper, dialogue de confirmation utilisateur), recherche globale
// Ctrl+K, filtre par groupe et lien fiche utilisateur → codes.
// L'API interne /_ui/api/* est mockée avec un état en mémoire.
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createMemoryHistory } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.vue'
import { creerRouter } from './router'

const pool = {
  id: 'eu-west-3_Test', name: 'test', region: 'eu-west-3', users: 2, groups: 1,
  clients: 1, mfa: 'OPTIONAL', passwordPolicy: '8 caractères min.', created: '',
  policy: { minimumLength: 8, requireUppercase: true, requireLowercase: true, requireNumbers: true, requireSymbols: false },
}
const utilisateur = (nom: string, email: string, groupes: string[]) => ({
  sub: `sub-${email}`, name: nom, email, username: email, status: 'Confirmé',
  rawStatus: 'CONFIRMED', groups: groupes, mfa: false, created: '', lastLogin: '',
  attributes: {},
})

let pools: any[]
let appels: { url: string; method: string; body: any }[]

function reponseJson(corps: unknown) {
  return { ok: true, status: 200, json: async () => corps }
}

function installerFetch() {
  pools = [{ ...pool }]
  appels = []
  vi.stubGlobal('fetch', vi.fn(async (url: string, options: any = {}) => {
    const method = options.method ?? 'GET'
    const body = options.body ? JSON.parse(options.body) : undefined
    appels.push({ url, method, body })
    if (url === '/_ui/api/vue-ensemble') return reponseJson({
      version: '0.6.0', endpoint: 'http://localhost:9229', pools: pools.length,
      utilisateurs: 2, groupes: 1, codesEnAttente: 1, activite: [],
      devCodes: false, codeDelivery: 'logs', db: ':memory:', seed: '',
    })
    if (url === '/_ui/api/pools' && method === 'GET') return reponseJson({ pools })
    if (url === '/_ui/api/pools' && method === 'POST') {
      const cree = { ...pool, id: 'eu-west-3_Nouveau', name: body.name }
      pools = [...pools, cree]
      return reponseJson({ pool: cree })
    }
    if (url.startsWith('/_ui/api/pools/') && method === 'DELETE') {
      pools = pools.filter((p) => !url.endsWith(encodeURIComponent(p.id)))
      return reponseJson({})
    }
    if (url === '/_ui/api/codes') return reponseJson({ codes: [
      { id: 1, kind: 'confirmation', email: 'marie@exemple.fr', code: '123456', expires: '', used: false },
    ] })
    if (url.endsWith('/clients')) return reponseJson({ clients: [
      { id: 'client-test', name: 'web', hasSecret: false, flows: [], tokenValidity: '' },
    ] })
    if (url.endsWith('/utilisateurs')) return reponseJson({ utilisateurs: [
      utilisateur('Marie Dupont', 'marie@exemple.fr', ['super-admin']),
      utilisateur('Paul Martin', 'paul@exemple.fr', null as any), // régression : groups null ne doit pas blanchir la page
    ] })
    if (url.endsWith('/groupes')) return reponseJson({ groupes: [
      { name: 'super-admin', description: 'Admins', precedence: 1, members: 1 },
    ] })
    if (url === '/_ui/api/testeur/connexion') return reponseJson({ challenge: 'MFA_SETUP', session: 'session-setup' })
    if (url === '/_ui/api/testeur/enrolement') return reponseJson({ secret: 'JBSWY3DPEHPK3PXP', session: 'session-validation' })
    if (url === '/_ui/api/testeur/enrolement/valider') {
      if (body.code !== '123456') return { ok: false, status: 400, json: async () => ({ erreur: 'Invalid code', type: 'CodeMismatchException' }) }
      return reponseJson({ jetons: { idToken: 'id-token-test', accessToken: 'access-test', refreshToken: 'refresh-test', expiresIn: 3600 } })
    }
    if (url.endsWith('/action')) return reponseJson({})
    return reponseJson({})
  }))
}

async function monter(route = '/dashboard'): Promise<VueWrapper> {
  const router = creerRouter(createMemoryHistory())
  await router.push(route)
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

function bouton(wrapper: VueWrapper, texte: string) {
  const b = wrapper.findAll('button').find((x) => x.text().includes(texte))
  if (!b) throw new Error(`bouton introuvable : ${texte} — ${wrapper.text().slice(0, 400)}`)
  return b
}

beforeEach(() => {
  localStorage.clear()
  installerFetch()
})
afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('console Gognito', () => {
  it('crée un pool via le formulaire (P2-L5-F01-T4)', async () => {
    const wrapper = await monter('/pools')
    await bouton(wrapper, 'Nouvel annuaire').trigger('click')
    const champNom = wrapper.find('.modal input')
    await champNom.setValue('mon-app')
    await bouton(wrapper, 'Créer').trigger('click')
    await flushPromises()
    const post = appels.find((a) => a.url === '/_ui/api/pools' && a.method === 'POST')
    expect(post?.body.name).toBe('mon-app')
    expect(wrapper.text()).toContain('mon-app')
  })

  it('suppression de pool : nom à retaper avant activation (P2-L5-F02-T4)', async () => {
    const wrapper = await monter('/pools')
    await bouton(wrapper, 'Supprimer').trigger('click')
    const confirmer = bouton(wrapper, 'Supprimer définitivement')
    expect((confirmer.element as HTMLButtonElement).disabled).toBe(true)
    await wrapper.find('.modal input').setValue('mauvais-nom')
    expect((bouton(wrapper, 'Supprimer définitivement').element as HTMLButtonElement).disabled).toBe(true)
    await wrapper.find('.modal input').setValue('test')
    const actif = bouton(wrapper, 'Supprimer définitivement')
    expect((actif.element as HTMLButtonElement).disabled).toBe(false)
    await actif.trigger('click')
    await flushPromises()
    expect(appels.some((a) => a.method === 'DELETE' && a.url.includes('eu-west-3_Test'))).toBe(true)
  })

  it('action destructive utilisateur : confirmation avant appel API (P2-L5-F02-T4)', async () => {
    const wrapper = await monter('/users')
    await wrapper.findAll('button').filter((b) => b.text() === 'Ouvrir')[0].trigger('click')
    await bouton(wrapper, 'Supprimer le compte').trigger('click')
    // Aucun appel d'action avant confirmation explicite.
    expect(appels.some((a) => a.url.endsWith('/action'))).toBe(false)
    expect(wrapper.text()).toContain('Confirmer cette action ?')
    await bouton(wrapper, 'Annuler').trigger('click')
    expect(appels.some((a) => a.url.endsWith('/action'))).toBe(false)
    await bouton(wrapper, 'Supprimer le compte').trigger('click')
    const dialogues = wrapper.findAll('.modal')
    const confirmer = dialogues[dialogues.length - 1]
      .findAll('button').find((b) => b.text().includes('Supprimer'))!
    await confirmer.trigger('click')
    await flushPromises()
    const action = appels.find((a) => a.url.endsWith('/action'))
    expect(action?.body.action).toBe('delete')
  })

  it('recherche globale Ctrl+K : trouver et ouvrir un utilisateur', async () => {
    const wrapper = await monter('/dashboard')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true }))
    await flushPromises()
    const champ = wrapper.find('.palette input')
    expect(champ.exists()).toBe(true)
    await champ.setValue('marie')
    await champ.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(wrapper.find('.palette').exists()).toBe(false)
    expect(wrapper.text()).toContain('marie@exemple.fr')
  })

  it('filtre utilisateurs par groupe et lien fiche → codes en attente', async () => {
    const wrapper = await monter('/users')
    expect(wrapper.text()).toContain('Paul Martin')
    const selects = wrapper.findAll('.toolbar select')
    await selects[1].setValue('super-admin')
    expect(wrapper.text()).toContain('Marie Dupont')
    expect(wrapper.text()).not.toContain('Paul Martin')
    await wrapper.findAll('button').filter((b) => b.text() === 'Ouvrir')[0].trigger('click')
    await bouton(wrapper, 'Codes en attente (1)').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Codes de marie@exemple.fr')
    expect(wrapper.text()).toContain('123456')
  })

  it('états vide et erreur affichés (P0-L1-F03-T5)', async () => {
    const wrapper = await monter('/codes')
    expect(wrapper.text()).toContain('123456')
    // API injoignable : message d'erreur + réessayer.
    vi.stubGlobal('fetch', vi.fn(async () => { throw new Error('down') }))
    const wrapper2 = await monter('/dashboard')
    expect(wrapper2.text()).toContain('API interne injoignable')
    expect(wrapper2.text()).toContain('Réessayer')
  })

  it('enrôlement TOTP dans le testeur : MFA_SETUP → QR + secret → code faux puis jetons', async () => {
    const wrapper = await monter('/testeur')
    await bouton(wrapper, 'Se connecter').trigger('click')
    await flushPromises()
    // Écran d'enrôlement : QR SVG, secret en clair, aide humaine.
    expect(wrapper.text()).toContain('Activer la double authentification')
    expect(wrapper.find('.qr-enrolement svg').exists()).toBe(true)
    expect(wrapper.text()).toContain('JBSWY3DPEHPK3PXP')
    const champCode = wrapper.find('input[placeholder="123456"]')
    // Code faux : erreur affichée, on reste sur l'écran, QR toujours là.
    await champCode.setValue('000000')
    await bouton(wrapper, 'Valider et terminer').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Code refusé')
    expect(wrapper.find('.qr-enrolement svg').exists()).toBe(true)
    // Bon code : jetons affichés, confirmation d'activation.
    await champCode.setValue('123456')
    await bouton(wrapper, 'Valider et terminer').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Connexion réussie')
    expect(wrapper.text()).toContain('Double authentification activée')
    const validation = appels.filter((a) => a.url === '/_ui/api/testeur/enrolement/valider')
    expect(validation[1].body.session).toBe('session-validation')
  })
})
