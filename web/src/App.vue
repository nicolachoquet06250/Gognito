<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { seedYaml, type Pool, type AppClient, type User, type Group, type LocalCode } from './data'

type View = 'dashboard' | 'pools' | 'users' | 'groups' | 'codes' | 'testeur' | 'seed' | 'reglages'
const view = ref<View>('dashboard')
const dark = ref(window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false)
const toast = ref('')
const chargement = ref(true)
const erreurApi = ref('')
const pools = ref<Pool[]>([])
const clients = ref<AppClient[]>([])
const users = ref<User[]>([])
const groups = ref<Group[]>([])
const codes = ref<LocalCode[]>([])
const vueEnsemble = ref<any>(null)
const selectedPool = ref<Pool | null>(null)
const search = ref('')
const statusFilter = ref('Tous')
const selectedUser = ref<User | null>(null)
const showCreateUser = ref(false)
const showCreatePool = ref(false)
const newUser = ref({ name: '', email: '', group: '' })
const newPool = ref({ name: '', mfa: 'OPTIONAL' })

const testEmail = ref('nicolas@exemple.fr')
const testPassword = ref('Owner!2026')
const testStep = ref<'login' | 'mfa' | 'tokens'>('login')
const testCode = ref('')
const testError = ref('')
const testSession = ref('')
const testChallenge = ref('SOFTWARE_TOKEN_MFA')
const testJetons = ref<any>(null)

async function api(chemin: string, options?: RequestInit) {
  const reponse = await fetch(chemin, options)
  const corps = await reponse.json().catch(() => ({}))
  if (!reponse.ok) throw corps
  return corps
}

async function chargerPool() {
  if (!selectedPool.value) { clients.value = []; users.value = []; groups.value = []; return }
  const id = encodeURIComponent(selectedPool.value.id)
  const [c, u, g] = await Promise.all([
    api(`/_ui/api/pools/${id}/clients`),
    api(`/_ui/api/pools/${id}/utilisateurs`),
    api(`/_ui/api/pools/${id}/groupes`),
  ])
  clients.value = c.clients; users.value = u.utilisateurs; groups.value = g.groupes
}

async function charger() {
  chargement.value = true; erreurApi.value = ''
  try {
    const [ve, p, co] = await Promise.all([
      api('/_ui/api/vue-ensemble'), api('/_ui/api/pools'), api('/_ui/api/codes'),
    ])
    vueEnsemble.value = ve; pools.value = p.pools; codes.value = co.codes
    if (!selectedPool.value && pools.value.length) selectedPool.value = pools.value[0]
    await chargerPool()
  } catch {
    erreurApi.value = 'API interne injoignable : le binaire Go tourne-t-il ?'
  } finally { chargement.value = false }
}
onMounted(charger)
const minuteurCodes = setInterval(() => { if (view.value === 'codes') charger() }, 5000)
onUnmounted(() => clearInterval(minuteurCodes))
watch(selectedPool, () => { chargerPool().catch(() => {}) })
watch(view, (v) => { if (v === 'codes' || v === 'dashboard') charger() })

const nav: { id: View; label: string; sub: string; icon: string }[] = [
  { id: 'dashboard', label: 'Vue d’ensemble', sub: 'État du service local', icon: 'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z' },
  { id: 'pools', label: 'Groupes d’utilisateurs', sub: 'User pools', icon: 'M12 3l9 5-9 5-9-5 9-5zM3 13l9 5 9-5' },
  { id: 'users', label: 'Utilisateurs', sub: 'Comptes et statuts', icon: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8' },
  { id: 'groups', label: 'Groupes', sub: 'Rôles dans les jetons', icon: 'M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM23 21v-2a4 4 0 0 0-3-3.9' },
  { id: 'codes', label: 'Codes locaux', sub: 'Confirmation, reset, SMS simulé', icon: 'M4 6h16v12H4zM4 7l8 6 8-6' },
  { id: 'testeur', label: 'Testeur de connexion', sub: 'Login, MFA, jetons décodés', icon: 'M9 3h6M10 3v6L4.5 19a2 2 0 0 0 1.8 3h11.4a2 2 0 0 0 1.8-3L14 9V3' },
  { id: 'seed', label: 'Seed', sub: 'État déclaré au démarrage', icon: 'M12 22V10M12 10C12 6 9 3 5 3c0 4 3 7 7 7zM12 13c0-4 3-7 7-7 0 4-3 7-7 7z' },
  { id: 'reglages', label: 'Réglages locaux', sub: 'Livraison des codes, reset', icon: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19 12a7 7 0 0 0-.1-1.2l2-1.6-2-3.4-2.4 1a7 7 0 0 0-2-1.2L14 3h-4l-.5 2.6a7 7 0 0 0-2 1.2l-2.4-1-2 3.4 2 1.6A7 7 0 0 0 5 12c0 .4 0 .8.1 1.2l-2 1.6 2 3.4 2.4-1a7 7 0 0 0 2 1.2L10 21h4l.5-2.6a7 7 0 0 0 2-1.2l2.4 1 2-3.4-2-1.6c.1-.4.1-.8.1-1.2z' },
]

const titles: Record<View, [string, string]> = {
  dashboard: ['Vue d’ensemble', 'Votre Cognito local, en un coup d’œil.'],
  pools: ['Groupes d’utilisateurs', 'Chaque groupe (user pool) est un annuaire isolé, avec ses applications, ses utilisateurs et ses clés de signature.'],
  users: ['Utilisateurs', 'Les comptes du groupe sélectionné, leur statut et leurs groupes.'],
  groups: ['Groupes', 'Les groupes deviennent des rôles dans les jetons (claim cognito:groups).'],
  codes: ['Codes locaux', 'En production, ces codes partiraient par email ou SMS. Ici, ils restent sur votre machine.'],
  testeur: ['Testeur de connexion', 'Essayez un vrai parcours : mot de passe, double authentification, puis les jetons décodés.'],
  seed: ['Seed', 'L’état déclaré dans votre fichier YAML, appliqué à chaque démarrage.'],
  reglages: ['Réglages locaux', 'Uniquement des réglages de développement — rien ici n’existe dans le vrai Cognito.'],
}

const filteredUsers = computed(() =>
  users.value.filter(
    (u) =>
      (statusFilter.value === 'Tous' || u.status === statusFilter.value) &&
      (u.name + u.email).toLowerCase().includes(search.value.toLowerCase()),
  ),
)

const envSnippet = computed(() =>
  selectedPool.value && clients.value.length
    ? `COGNITO_ENDPOINT=${vueEnsemble.value?.endpoint ?? 'http://localhost:9229'}
COGNITO_USER_POOL_ID=${selectedPool.value.id}
COGNITO_CLIENT_ID=${clients.value[0].id}`
    : 'Aucun pool seedé : fournissez un seed YAML au démarrage (COGNITO_LOCAL_SEED).',
)

function notify(message: string) {
  toast.value = message
  setTimeout(() => (toast.value = ''), 2600)
}

async function copy(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    notify(`${label} copié dans le presse-papiers`)
  } catch { notify(label) }
}

function createUser() { notify('Création via l’API Admin : phase 2 — en phase 1, ajoutez l’utilisateur au seed') }
function createPool() { notify('Création de pool via l’API Admin : phase 2 — en phase 1, déclarez le pool dans le seed') }

function decoderJwt(token: string): Record<string, any> {
  try {
    const partie = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    return JSON.parse(atob(partie.padEnd(Math.ceil(partie.length / 4) * 4, '=')))
  } catch { return {} }
}

const claims = computed<[string, string][]>(() => {
  if (!testJetons.value) return [['sub', '—'], ['cognito:groups', '(connectez-vous pour voir les claims réels)']]
  const c = decoderJwt(testJetons.value.idToken)
  return Object.entries(c).map(([k, v]) => [k, Array.isArray(v) ? v.join(', ') : String(v)])
})

async function testLogin() {
  testError.value = ''
  if (!clients.value.length) { testError.value = 'Aucune application dans ce pool.'; return }
  try {
    const res = await api('/_ui/api/testeur/connexion', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ clientId: clients.value[0].id, email: testEmail.value, password: testPassword.value }),
    })
    if (res.challenge) {
      testChallenge.value = res.challenge; testSession.value = res.session; testStep.value = 'mfa'
    } else {
      testJetons.value = res.jetons; testStep.value = 'tokens'
    }
  } catch (e: any) {
    testError.value = `${e?.erreur ?? 'Connexion refusée.'} (${e?.type ?? 'erreur'})`
  }
}

async function testMfa() {
  testError.value = ''
  try {
    const res = await api('/_ui/api/testeur/challenge', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ clientId: clients.value[0].id, email: testEmail.value,
        session: testSession.value, code: testCode.value, challenge: testChallenge.value }),
    })
    if (res.challenge) { testSession.value = res.session; testChallenge.value = res.challenge }
    else { testJetons.value = res.jetons; testStep.value = 'tokens' }
  } catch (e: any) {
    testError.value = `${e?.erreur ?? 'Code refusé.'} (${e?.type ?? 'erreur'})`
  }
}
</script>

<template>
  <div class="app" :class="{ dark }">
    <aside class="sidebar">
      <div class="brand">
        <div class="logo">G</div>
        <div>
          <strong>Gognito</strong>
          <span>Console locale</span>
        </div>
      </div>

      <nav>
        <button
          v-for="item in nav"
          :key="item.id"
          :class="{ active: view === item.id }"
          @click="view = item.id"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path :d="item.icon" /></svg>
          <span><b>{{ item.label }}</b><small>{{ item.sub }}</small></span>
          <em v-if="item.id === 'codes' && codes.length">{{ codes.length }}</em>
        </button>
      </nav>

      <div class="sidebar-foot">
        <div class="local-badge">Développement local uniquement</div>
        <p>Ne pas exposer, ne pas utiliser en production.</p>
        <button class="ghost" @click="dark = !dark">{{ dark ? 'Thème clair' : 'Thème sombre' }}</button>
      </div>
    </aside>

    <main>
      <p v-if="chargement" class="card">Chargement des données locales…</p>
      <p v-else-if="erreurApi" class="card error">{{ erreurApi }} <button class="link" @click="charger">Réessayer</button></p>
      <p v-else-if="!pools.length" class="card">Aucun groupe d’utilisateurs pour l’instant. Démarrez avec un seed : <span class="mono">COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml</span></p>
      <header class="topbar">
        <div>
          <h1>{{ titles[view][0] }}</h1>
          <p>{{ titles[view][1] }}</p>
        </div>
        <div class="pool-picker">
          <label>Annuaire actif (user pool)</label>
          <select v-model="selectedPool">
            <option v-for="pool in pools" :key="pool.id" :value="pool">{{ pool.name }}</option>
          </select>
        </div>
      </header>

      <!-- Vue d'ensemble -->
      <section v-if="view === 'dashboard'" class="stack">
        <div class="grid stats">
          <article class="card stat"><span>Service</span><strong class="ok">● En ligne</strong><small>{{ vueEnsemble?.endpoint }} · v{{ vueEnsemble?.version }}</small></article>
          <article class="card stat"><span>Groupes d’utilisateurs</span><strong>{{ pools.length }}</strong><small>{{ pools.map((p) => p.name).join(' · ') }}</small></article>
          <article class="card stat"><span>Utilisateurs (annuaire actif)</span><strong>{{ selectedPool?.users ?? 0 }}</strong><small>{{ users.filter(u => u.status === 'À confirmer').length }} à confirmer</small></article>
          <article class="card stat"><span>Codes en attente</span><strong>{{ codes.length }}</strong><small><button class="link" @click="view = 'codes'">Voir les codes locaux</button></small></article>
        </div>

        <div class="grid two">
          <article class="card">
            <h2>Brancher votre application</h2>
            <p class="muted">Changez uniquement l’endpoint : votre code Cognito reste le même, en local comme en production.</p>
            <pre>{{ envSnippet }}</pre>
            <button class="primary" @click="copy(envSnippet, 'Configuration')">Copier la configuration</button>
          </article>
          <article class="card">
            <h2>Par où commencer ?</h2>
            <ol class="steps">
              <li><b>Créez un utilisateur</b> ou utilisez un compte du seed.</li>
              <li><b>Récupérez son code</b> dans « Codes locaux », comme un email reçu.</li>
              <li><b>Testez la connexion</b> et lisez les jetons dans le testeur.</li>
            </ol>
            <button class="secondary" @click="view = 'testeur'">Ouvrir le testeur de connexion</button>
          </article>
        </div>

        <article class="card">
          <h2>Activité récente</h2>
          <ul class="activity">
            <li v-for="(a, i) in (vueEnsemble?.activite ?? [])" :key="i"><span class="dot ok"></span> {{ a.message }} <small>{{ new Date(a.quand).toLocaleTimeString('fr-FR') }}</small></li>
            <li v-if="!(vueEnsemble?.activite?.length)"><span class="dot"></span> Aucune activité pour l’instant <small>connectez-vous ou inscrivez un utilisateur</small></li>
          </ul>
        </article>
      </section>

      <!-- Pools -->
      <section v-if="view === 'pools'" class="stack">
        <div class="row end"><button class="primary" @click="showCreatePool = true">Nouveau groupe d’utilisateurs</button></div>
        <div class="grid two">
          <article v-for="pool in pools" :key="pool.id" class="card pool" :class="{ selected: selectedPool?.id === pool.id }">
            <div class="row between"><h2>{{ pool.name }}</h2><span class="pill">{{ pool.region }}</span></div>
            <p class="mono muted">{{ pool.id }}</p>
            <dl>
              <div><dt>Utilisateurs</dt><dd>{{ pool.users }}</dd></div>
              <div><dt>Applications</dt><dd>{{ pool.clients }}</dd></div>
              <div><dt>Groupes</dt><dd>{{ pool.groups }}</dd></div>
              <div><dt>Double authentification</dt><dd>{{ pool.mfa === 'OPTIONAL' ? 'Optionnelle' : pool.mfa === 'ON' ? 'Obligatoire' : 'Désactivée' }}</dd></div>
            </dl>
            <p class="muted">Mot de passe : {{ pool.passwordPolicy }}</p>
            <div class="row">
              <button class="secondary" @click="selectedPool = pool; notify('Annuaire actif : ' + pool.name)">Activer</button>
              <button class="ghost" @click="copy(pool.id, 'Identifiant du groupe')">Copier l’identifiant</button>
            </div>
          </article>
        </div>

        <article class="card">
          <h2>Applications du groupe actif <small class="muted">(app clients)</small></h2>
          <p class="muted">Chaque application qui se connecte a son identifiant. Le secret, quand il existe, n’est montré qu’à la création.</p>
          <div class="table-wrap"><table>
            <thead><tr><th>Application</th><th>Identifiant</th><th>Secret</th><th>Connexions autorisées</th><th>Durées</th></tr></thead>
            <tbody>
              <tr v-for="client in clients" :key="client.id">
                <td><b>{{ client.name }}</b></td>
                <td class="mono">{{ client.id.slice(0, 18) }}… <button class="link" @click="copy(client.id, 'Client ID')">copier</button></td>
                <td>{{ client.hasSecret ? 'Oui (affiché une fois)' : 'Non' }}</td>
                <td>{{ client.flows.join(' · ') }}</td>
                <td>{{ client.tokenValidity }}</td>
              </tr>
            </tbody>
          </table></div>
        </article>
      </section>

      <!-- Utilisateurs -->
      <section v-if="view === 'users'" class="stack">
        <div class="toolbar card">
          <input v-model="search" type="search" placeholder="Rechercher un nom ou un email…" />
          <select v-model="statusFilter">
            <option>Tous</option><option>Confirmé</option><option>À confirmer</option>
            <option>Mot de passe temporaire</option><option>Désactivé</option>
          </select>
          <button class="primary" @click="showCreateUser = true">Créer un utilisateur</button>
        </div>
        <article class="card">
          <div class="table-wrap"><table>
            <thead><tr><th>Utilisateur</th><th>Statut</th><th>Groupes</th><th>Double auth.</th><th>Dernière connexion</th><th></th></tr></thead>
            <tbody>
              <tr v-for="user in filteredUsers" :key="user.sub">
                <td><b>{{ user.name }}</b><br /><span class="muted">{{ user.email }}</span></td>
                <td><span class="pill" :data-status="user.status">{{ user.status }}</span></td>
                <td><span v-for="g in user.groups" :key="g" class="pill soft">{{ g }}</span><span v-if="!user.groups.length" class="muted">—</span></td>
                <td>{{ user.mfa ? 'TOTP actif' : 'Non' }}</td>
                <td>{{ user.lastLogin }}</td>
                <td><button class="secondary small" @click="selectedUser = user">Ouvrir</button></td>
              </tr>
              <tr v-if="!filteredUsers.length"><td colspan="6" class="empty">Aucun utilisateur ne correspond. Essayez un autre filtre, ou créez un compte de test.</td></tr>
            </tbody>
          </table></div>
        </article>
      </section>

      <!-- Groupes -->
      <section v-if="view === 'groups'" class="stack">
        <div class="grid three">
          <article v-for="group in groups" :key="group.name" class="card">
            <div class="row between"><h2 class="mono">{{ group.name }}</h2><span class="pill soft">{{ group.members }} membre{{ group.members > 1 ? 's' : '' }}</span></div>
            <p>{{ group.description }}</p>
            <p class="muted">Précédence {{ group.precedence }} · apparaît dans <span class="mono">cognito:groups</span></p>
            <button class="secondary" @click="notify('Gestion des membres : phase 2')">Gérer les membres</button>
          </article>
        </div>
        <article class="card hint">
          <h2>À quoi sert un groupe ?</h2>
          <p>Votre application lit les groupes dans le jeton de connexion pour décider des droits. Ici, <b>super-admin</b> ouvre l’administration d’ArduinoBlock Studio, <b>support</b> et <b>finance</b> ouvrent des parties limitées.</p>
        </article>
      </section>

      <!-- Codes -->
      <section v-if="view === 'codes'" class="stack">
        <article class="card">
          <h2>Boîte locale</h2>
          <p class="muted">Ces codes sont aussi dans les logs et, si configuré, dans Mailpit. Ils expirent comme les vrais.</p>
          <div class="table-wrap"><table>
            <thead><tr><th>Type</th><th>Pour</th><th>Code</th><th>Expiration</th><th></th></tr></thead>
            <tbody>
              <tr v-for="code in codes" :key="code.id" :class="{ used: code.used }">
                <td>{{ code.kind }}</td><td>{{ code.email }}</td>
                <td class="code">{{ code.code }}</td><td>{{ code.expires }}</td>
                <td><button class="secondary small" :disabled="code.used" @click="copy(code.code, 'Code')">Copier</button></td>
              </tr>
            </tbody>
          </table></div>
        </article>
      </section>

      <!-- Testeur -->
      <section v-if="view === 'testeur'" class="grid two">
        <article class="card">
          <h2>{{ testStep === 'login' ? 'Se connecter' : testStep === 'mfa' ? 'Double authentification' : 'Connexion réussie' }}</h2>
          <template v-if="testStep === 'login'">
            <p class="muted">Essayez <b>nicolas@exemple.fr</b> / Owner!2026 (TOTP actif, secret du seed d’exemple) ou <b>marie@exemple.fr</b> / Maker!2026. Parcours réel contre le serveur local.</p>
            <label>Email<input v-model="testEmail" type="email" /></label>
            <label>Mot de passe<input v-model="testPassword" type="password" /></label>
            <p v-if="testError" class="error">{{ testError }}</p>
            <button class="primary" @click="testLogin">Se connecter</button>
          </template>
          <template v-else-if="testStep === 'mfa'">
            <p class="muted">Le serveur répond un <b>challenge</b> <span class="mono">SOFTWARE_TOKEN_MFA</span> : saisissez le code de votre application d’authentification. Code réel de votre application d’authentification.</p>
            <label>Code à 6 chiffres<input v-model="testCode" inputmode="numeric" maxlength="6" placeholder="123456" /></label>
            <p v-if="testError" class="error">{{ testError }}</p>
            <div class="row"><button class="primary" @click="testMfa">Valider</button><button class="ghost" @click="testStep = 'login'">Recommencer</button></div>
          </template>
          <template v-else>
            <p class="ok-text">Jetons émis : identité, accès et session (refresh). Votre application vérifie la signature avec les clés publiques du groupe.</p>
            <p class="mono muted">JWKS : {{ vueEnsemble?.endpoint }}/{{ selectedPool?.id }}/.well-known/jwks.json</p>
            <button class="secondary" @click="testStep = 'login'; testCode = ''">Refaire un test</button>
          </template>
        </article>

        <article class="card">
          <h2>Ce que contient le jeton d’identité</h2>
          <p class="muted">Les « claims » que votre application lit après vérification de la signature RS256.</p>
          <dl class="claims">
            <div v-for="[key, value] in claims" :key="key"><dt class="mono">{{ key }}</dt><dd>{{ value }}</dd></div>
          </dl>
          <pre class="jwt">{{ testJetons?.idToken ?? 'Le jeton d’identité réel apparaîtra ici après connexion.' }}</pre>
        </article>
      </section>

      <!-- Seed -->
      <section v-if="view === 'seed'" class="grid two">
        <article class="card">
          <h2>Fichier appliqué au démarrage</h2>
          <p class="muted">Idempotent : redémarrer ne duplique rien et n’écrase pas les mots de passe modifiés.</p>
          <pre>{{ seedYaml }}</pre>
          <button class="secondary" @click="copy(seedYaml, 'Seed YAML')">Copier le seed</button>
        </article>
        <article class="card">
          <h2>État appliqué</h2>
          <ul class="activity">
            <li v-for="pool in pools" :key="pool.id"><span class="dot ok"></span> Groupe {{ pool.name }} <small class="mono">{{ pool.id }}</small></li>
            <li><span class="dot ok"></span> {{ vueEnsemble?.groupes ?? 0 }} groupes · {{ vueEnsemble?.utilisateurs ?? 0 }} utilisateurs <small>état réel de la base locale</small></li>
          </ul>
          <button class="secondary" @click="notify('Export YAML de l’état courant : phase 2')">Exporter l’état courant en YAML</button>
        </article>
      </section>

      <!-- Réglages -->
      <section v-if="view === 'reglages'" class="stack">
        <article class="card">
          <h2>Livraison des codes</h2>
          <label class="check"><input type="checkbox" checked /> Logs du conteneur (toujours)</label>
          <label class="check"><input type="checkbox" disabled :checked="(vueEnsemble?.codeDelivery ?? '').includes('smtp') || (vueEnsemble?.codeDelivery ?? '').includes('mailpit')" /> Email local via Mailpit <small class="muted">(COGNITO_LOCAL_CODE_DELIVERY)</small></label>
          <label class="check"><input type="checkbox" disabled :checked="vueEnsemble?.devCodes" /> Endpoint dev <span class="mono">/_dev/codes</span> pour les tests automatisés <span class="pill warn">désactivé par défaut</span></label>
        </article>
        <article class="card">
          <h2>Données locales</h2>
          <p class="muted">Base : <span class="mono">{{ vueEnsemble?.db }}</span> · seed : <span class="mono">{{ vueEnsemble?.seed || 'aucun' }}</span>. Réinitialiser repart du seed seul (endpoint dev, désactivé par défaut).</p>
          <div class="row">
            <button class="secondary" @click="notify('Sauvegarde = copie du fichier SQLite')">Télécharger une sauvegarde</button>
            <button class="danger" @click="notify('Réinitialisation : confirmation forte dans le produit')">Réinitialiser les données</button>
          </div>
        </article>
        <article class="card hint">
          <h2>Rappel</h2>
          <p>Cette console administre des comptes de test sur votre machine. Elle n’a pas vocation à être exposée ni utilisée en production.</p>
        </article>
      </section>
    </main>

    <!-- Fiche utilisateur -->
    <div v-if="selectedUser" class="overlay" @click.self="selectedUser = null">
      <article class="drawer card">
        <div class="row between"><h2>{{ selectedUser.name }}</h2><button class="ghost" @click="selectedUser = null">Fermer</button></div>
        <p class="muted">{{ selectedUser.email }} · <span class="mono">{{ selectedUser.sub }}</span></p>
        <dl class="claims">
          <div><dt>Statut</dt><dd>{{ selectedUser.status }}</dd></div>
          <div><dt>Groupes</dt><dd>{{ selectedUser.groups.join(', ') || 'aucun' }}</dd></div>
          <div><dt>Double authentification</dt><dd>{{ selectedUser.mfa ? 'TOTP actif' : 'Non enrôlée' }}</dd></div>
          <div><dt>Créé</dt><dd>{{ selectedUser.created }}</dd></div>
          <div><dt>Dernière connexion</dt><dd>{{ selectedUser.lastLogin }}</dd></div>
        </dl>
        <div class="actions">
          <button class="secondary" @click="notify('Réinitialisation via ForgotPassword ou le seed (phase 1)')">Réinitialiser le mot de passe</button>
          <button class="secondary" @click="notify('Révocation via GlobalSignOut (phase 1)')">Déconnecter partout</button>
          <button class="danger" @click="notify('Suppression : confirmation explicite dans le produit')">Supprimer le compte</button>
        </div>
      </article>
    </div>

    <!-- Création utilisateur -->
    <div v-if="showCreateUser" class="overlay" @click.self="showCreateUser = false">
      <article class="modal card">
        <h2>Créer un utilisateur de test</h2>
        <p class="muted">Il recevra un mot de passe temporaire et devra le changer à la première connexion.</p>
        <label>Nom<input v-model="newUser.name" placeholder="Marie Dupont" /></label>
        <label>Email<input v-model="newUser.email" type="email" placeholder="marie@exemple.fr" /></label>
        <label>Groupe (optionnel)
          <select v-model="newUser.group"><option value="">Aucun</option><option v-for="g in groups" :key="g.name">{{ g.name }}</option></select>
        </label>
        <div class="row end"><button class="ghost" @click="showCreateUser = false">Annuler</button><button class="primary" @click="createUser">Créer</button></div>
      </article>
    </div>

    <!-- Création pool -->
    <div v-if="showCreatePool" class="overlay" @click.self="showCreatePool = false">
      <article class="modal card">
        <h2>Nouveau groupe d’utilisateurs</h2>
        <p class="muted">Un annuaire isolé, avec ses propres clés de signature. Équivalent AWS : <span class="mono">CreateUserPool</span>.</p>
        <label>Nom<input v-model="newPool.name" placeholder="mon-application" /></label>
        <label>Double authentification
          <select v-model="newPool.mfa"><option value="OFF">Désactivée</option><option value="OPTIONAL">Optionnelle</option><option value="ON">Obligatoire</option></select>
        </label>
        <div class="row end"><button class="ghost" @click="showCreatePool = false">Annuler</button><button class="primary" @click="createPool">Créer</button></div>
      </article>
    </div>

    <div v-if="toast" class="toast">{{ toast }}</div>
  </div>
</template>
