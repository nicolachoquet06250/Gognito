<script setup lang="ts">
import { computed, ref } from 'vue'
import { pools, clients, initialUsers, groups, codes, seedYaml, type User } from './data'

type View = 'dashboard' | 'pools' | 'users' | 'groups' | 'codes' | 'testeur' | 'seed' | 'reglages'
const view = ref<View>('dashboard')
const dark = ref(false)
const toast = ref('')
const selectedPool = ref(pools[0])
const users = ref<User[]>([...initialUsers])
const search = ref('')
const statusFilter = ref('Tous')
const selectedUser = ref<User | null>(null)
const showCreateUser = ref(false)
const showCreatePool = ref(false)
const newUser = ref({ name: '', email: '', group: '' })
const newPool = ref({ name: '', mfa: 'OPTIONAL' })

// Testeur de connexion
const testEmail = ref('nicolas@exemple.fr')
const testPassword = ref('Owner!2026')
const testStep = ref<'login' | 'mfa' | 'tokens'>('login')
const testCode = ref('')
const testError = ref('')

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

const envSnippet = computed(
  () =>
    `COGNITO_ENDPOINT=http://localhost:9229\nCOGNITO_USER_POOL_ID=${selectedPool.value.id}\nCOGNITO_CLIENT_ID=${clients[0].id}`,
)

function notify(message: string) {
  toast.value = message
  setTimeout(() => (toast.value = ''), 2600)
}

async function copy(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    notify(`${label} copié dans le presse-papiers`)
  } catch {
    notify(label)
  }
}

function createUser() {
  if (!newUser.value.email.includes('@')) return notify('Adresse email invalide')
  users.value.unshift({
    sub: 'a1b2c3d4-…-nouveau',
    name: newUser.value.name || newUser.value.email.split('@')[0],
    email: newUser.value.email,
    status: 'Mot de passe temporaire',
    groups: newUser.value.group ? [newUser.value.group] : [],
    mfa: false,
    created: 'à l’instant',
    lastLogin: 'jamais',
  })
  showCreateUser.value = false
  newUser.value = { name: '', email: '', group: '' }
  notify('Utilisateur créé — mot de passe temporaire généré (maquette)')
}

function createPool() {
  if (!newPool.value.name.trim()) return notify('Donnez un nom au groupe d’utilisateurs')
  notify(`Groupe « ${newPool.value.name} » créé (maquette, non persisté)`)
  showCreatePool.value = false
  newPool.value = { name: '', mfa: 'OPTIONAL' }
}

function testLogin() {
  testError.value = ''
  if (!testEmail.value.includes('@') || testPassword.value.length < 6) {
    testError.value = 'Email ou mot de passe incorrect. (NotAuthorizedException)'
    return
  }
  const user = users.value.find((u) => u.email === testEmail.value)
  testStep.value = user?.mfa ? 'mfa' : 'tokens'
}

function testMfa() {
  if (!/^\d{6}$/.test(testCode.value)) {
    testError.value = 'Code incorrect, vérifiez et réessayez. (CodeMismatchException)'
    return
  }
  testError.value = ''
  testStep.value = 'tokens'
}

const testUser = computed(() => users.value.find((u) => u.email === testEmail.value))
const claims = computed(() => [
  ['sub', testUser.value?.sub ?? 'a1b2c3d4-…'],
  ['email', testEmail.value],
  ['name', testUser.value?.name ?? '—'],
  ['cognito:groups', (testUser.value?.groups ?? []).join(', ') || '(aucun)'],
  ['token_use', 'id'],
  ['aud', clients[0].id],
  ['iss', `http://localhost:9229/${selectedPool.value.id}`],
  ['exp', 'dans 60 minutes'],
])
</script>

<template>
  <div class="app" :class="{ dark }">
    <aside class="sidebar">
      <div class="brand">
        <div class="logo">G</div>
        <div>
          <strong>Gognito</strong>
          <span>Console locale · maquette</span>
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
          <em v-if="item.id === 'codes'">2</em>
        </button>
      </nav>

      <div class="sidebar-foot">
        <div class="local-badge">Développement local uniquement</div>
        <p>Ne pas exposer, ne pas utiliser en production.</p>
        <button class="ghost" @click="dark = !dark">{{ dark ? 'Thème clair' : 'Thème sombre' }}</button>
      </div>
    </aside>

    <main>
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
          <article class="card stat"><span>Service</span><strong class="ok">● En ligne</strong><small>http://localhost:9229 · v0.1.0-maquette</small></article>
          <article class="card stat"><span>Groupes d’utilisateurs</span><strong>{{ pools.length }}</strong><small>{{ pools.map((p) => p.name).join(' · ') }}</small></article>
          <article class="card stat"><span>Utilisateurs (annuaire actif)</span><strong>{{ selectedPool.users }}</strong><small>dont 1 à confirmer</small></article>
          <article class="card stat"><span>Codes en attente</span><strong>2</strong><small><button class="link" @click="view = 'codes'">Voir les codes locaux</button></small></article>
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
            <li><span class="dot ok"></span> Connexion réussie — nicolas@exemple.fr <small>il y a 4 min · challenge TOTP validé</small></li>
            <li><span class="dot warn"></span> Inscription en attente de confirmation — lea@exemple.fr <small>il y a 18 min · code dans les codes locaux</small></li>
            <li><span class="dot"></span> Seed appliqué au démarrage <small>2 groupes, 3 rôles, 6 utilisateurs</small></li>
          </ul>
        </article>
      </section>

      <!-- Pools -->
      <section v-if="view === 'pools'" class="stack">
        <div class="row end"><button class="primary" @click="showCreatePool = true">Nouveau groupe d’utilisateurs</button></div>
        <div class="grid two">
          <article v-for="pool in pools" :key="pool.id" class="card pool" :class="{ selected: selectedPool.id === pool.id }">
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
            <button class="secondary" @click="notify('Gestion des membres : écran complet en phase 2')">Gérer les membres</button>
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
            <p class="muted">Essayez <b>nicolas@exemple.fr</b> (TOTP actif) ou <b>marie@exemple.fr</b> (sans TOTP). Mot de passe de maquette : n’importe lequel d’au moins 6 caractères.</p>
            <label>Email<input v-model="testEmail" type="email" /></label>
            <label>Mot de passe<input v-model="testPassword" type="password" /></label>
            <p v-if="testError" class="error">{{ testError }}</p>
            <button class="primary" @click="testLogin">Se connecter</button>
          </template>
          <template v-else-if="testStep === 'mfa'">
            <p class="muted">Le serveur répond un <b>challenge</b> <span class="mono">SOFTWARE_TOKEN_MFA</span> : saisissez le code de votre application d’authentification. En maquette, tout code de 6 chiffres convient.</p>
            <label>Code à 6 chiffres<input v-model="testCode" inputmode="numeric" maxlength="6" placeholder="123456" /></label>
            <p v-if="testError" class="error">{{ testError }}</p>
            <div class="row"><button class="primary" @click="testMfa">Valider</button><button class="ghost" @click="testStep = 'login'">Recommencer</button></div>
          </template>
          <template v-else>
            <p class="ok-text">Jetons émis : identité, accès et session (refresh). Votre application vérifie la signature avec les clés publiques du groupe.</p>
            <p class="mono muted">JWKS : http://localhost:9229/{{ selectedPool.id }}/.well-known/jwks.json</p>
            <button class="secondary" @click="testStep = 'login'; testCode = ''">Refaire un test</button>
          </template>
        </article>

        <article class="card">
          <h2>Ce que contient le jeton d’identité</h2>
          <p class="muted">Les « claims » que votre application lit après vérification de la signature RS256.</p>
          <dl class="claims">
            <div v-for="[key, value] in claims" :key="key"><dt class="mono">{{ key }}</dt><dd>{{ value }}</dd></div>
          </dl>
          <pre class="jwt">eyJraWQiOiJsb2NhbC1rZXktMSIsImFsZyI6IlJTMjU2In0.
eyJzdWIiOiJhMWIyYzNkNCIsImVtYWlsIjoi…In0.
signature…</pre>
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
            <li><span class="dot ok"></span> Groupe arduino-block-studio <small>identifiant stable</small></li>
            <li><span class="dot ok"></span> Application web <small>secret généré, affiché une fois</small></li>
            <li><span class="dot ok"></span> 3 groupes · 6 utilisateurs <small>dont 1 avec TOTP pré-enrôlé</small></li>
          </ul>
          <button class="secondary" @click="notify('Export YAML de l’état courant : phase 2')">Exporter l’état courant en YAML</button>
        </article>
      </section>

      <!-- Réglages -->
      <section v-if="view === 'reglages'" class="stack">
        <article class="card">
          <h2>Livraison des codes</h2>
          <label class="check"><input type="checkbox" checked /> Logs du conteneur (toujours)</label>
          <label class="check"><input type="checkbox" checked /> Email local via Mailpit</label>
          <label class="check"><input type="checkbox" /> Endpoint dev <span class="mono">/_dev/codes</span> pour les tests automatisés <span class="pill warn">désactivé par défaut</span></label>
        </article>
        <article class="card">
          <h2>Données locales</h2>
          <p class="muted">Base SQLite sur volume Docker, ou éphémère pour les tests. Réinitialiser repart du seed seul.</p>
          <div class="row">
            <button class="secondary" @click="notify('Sauvegarde = copie du fichier SQLite (maquette)')">Télécharger une sauvegarde</button>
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
          <button class="secondary" @click="notify('Email de réinitialisation envoyé en local (maquette)')">Réinitialiser le mot de passe</button>
          <button class="secondary" @click="notify('Toutes les sessions révoquées (maquette)')">Déconnecter partout</button>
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
