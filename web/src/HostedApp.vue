<script setup lang="ts">
// Phase 5 (P4-L1-F01-T1) : pages hébergées en Vue 3. Le serveur Go
// injecte window.__GOGNITO_HOSTED__ (pool, page, client, oauth, erreur,
// challenge…) et sert ce bundle depuis /ui/hosted.html ; les formulaires
// postent sur les mêmes endpoints /login, /signup, /forgotPassword.
// Sans bundle buildé, le serveur retombe sur le HTML serveur.
import { computed, ref } from 'vue'

interface IdP { name: string; url: string }
interface Donnees {
  page: string; title: string; poolName: string; color: string; logoUrl?: string
  clientId: string; oauth: string; error?: string; username?: string
  challenge?: string; session?: string; idps?: IdP[]
}
const d: Donnees = (window as any).__GOGNITO_HOSTED__ ?? {
  page: 'login', title: 'Connexion', poolName: 'Gognito', color: '#5b5bd6', clientId: '', oauth: '',
}
const username = ref(d.username ?? '')
const email = ref('')
const name = ref('')
const password = ref('')
const code = ref('')
const busy = ref(false)
const lien = (chemin: string) =>
  `${chemin}?client_id=${encodeURIComponent(d.clientId)}&oauth=${encodeURIComponent(d.oauth)}`
const action = computed(() => ({
  login: '/login', signup: '/signup', forgot: '/forgotPassword',
  challenge: '/login/challenge', 'signup-confirm': '/signup/confirm',
  'forgot-confirm': '/forgotPassword/confirm',
}[d.page] ?? '/login'))
const bouton = computed(() => ({
  login: 'Se connecter', signup: 'Créer mon compte', forgot: 'Recevoir un code',
  challenge: 'Valider', 'signup-confirm': 'Confirmer', 'forgot-confirm': 'Réinitialiser',
}[d.page] ?? 'Valider'))
</script>

<template>
  <main class="hosted" :style="{ '--accent': d.color }">
    <img v-if="d.logoUrl" :src="d.logoUrl" alt="" class="logo" />
    <p class="pool">{{ d.poolName }}</p>
    <h1>{{ d.title }}</h1>
    <p v-if="d.error" class="erreur" role="alert">{{ d.error }}</p>
    <p v-if="d.page === 'challenge'" class="muted">
      Double authentification requise ({{ d.challenge }}).
    </p>
    <p v-if="d.page === 'signup-confirm' || d.page === 'forgot-confirm'" class="muted">
      Code envoyé localement (voir logs ou IHM « Codes locaux »).
    </p>
    <form method="post" :action="action" @submit="busy = true">
      <input type="hidden" name="client_id" :value="d.clientId" />
      <input type="hidden" name="oauth" :value="d.oauth" />
      <input v-if="d.page === 'challenge' || d.page.endsWith('-confirm')" type="hidden" name="username" :value="username" />
      <input v-if="d.page === 'challenge'" type="hidden" name="challenge" :value="d.challenge" />
      <input v-if="d.page === 'challenge'" type="hidden" name="session" :value="d.session" />

      <template v-if="d.page === 'login'">
        <label>Email ou nom d'utilisateur
          <input v-model="username" name="username" required autocomplete="username" /></label>
        <label>Mot de passe
          <input v-model="password" name="password" type="password" required autocomplete="current-password" /></label>
      </template>
      <template v-else-if="d.page === 'signup'">
        <label>Email<input v-model="email" name="email" type="email" required autocomplete="email" /></label>
        <label>Nom<input v-model="name" name="name" autocomplete="name" /></label>
        <label>Mot de passe
          <input v-model="password" name="password" type="password" required autocomplete="new-password" /></label>
      </template>
      <template v-else-if="d.page === 'forgot'">
        <label>Email<input v-model="username" name="username" required autocomplete="email" /></label>
      </template>
      <template v-else>
        <label>Code<input v-model="code" name="code" required autocomplete="one-time-code" /></label>
        <label v-if="d.page === 'forgot-confirm'">Nouveau mot de passe
          <input v-model="password" name="password" type="password" required autocomplete="new-password" /></label>
      </template>
      <button type="submit" :disabled="busy">{{ busy ? '…' : bouton }}</button>
    </form>

    <template v-if="d.page === 'login'">
      <a v-for="idp in d.idps ?? []" :key="idp.name" class="idp" :href="idp.url">
        Se connecter avec {{ idp.name }}
      </a>
      <p class="liens">
        <a :href="lien('/signup')">Créer un compte</a> ·
        <a :href="lien('/forgotPassword')">Mot de passe oublié ?</a>
      </p>
    </template>
    <p v-else-if="d.page === 'signup'" class="liens">
      <a :href="lien('/login')">Déjà un compte ? Se connecter</a>
    </p>
    <p class="local">Gognito — développement local uniquement</p>
  </main>
</template>

<style>
body { font-family: system-ui, sans-serif; background: #f4f4f8; color: #1c1c28;
  display: grid; place-items: center; min-height: 100vh; margin: 0; }
.hosted { background: #fff; border-radius: 16px; padding: 2rem; max-width: 380px;
  width: 92%; box-sizing: border-box; box-shadow: 0 8px 32px rgba(0,0,0,.12); }
.hosted .logo { max-height: 48px; }
.hosted .pool { color: #6b6b7d; margin: 0; font-size: .9rem; }
.hosted h1 { font-size: 1.3rem; margin: .3rem 0 1rem; }
.hosted label { display: block; margin: .8rem 0 .3rem; font-size: .9rem; }
.hosted input { width: 100%; padding: .6rem; border: 1px solid #c9c9d4;
  border-radius: 8px; box-sizing: border-box; margin-top: .3rem; }
.hosted button { width: 100%; padding: .7rem; margin-top: 1rem; border: 0;
  border-radius: 8px; background: var(--accent); color: #fff; font-weight: 600; cursor: pointer; }
.hosted button:disabled { opacity: .6; }
.hosted a { color: var(--accent); }
.hosted .erreur { background: #fdecec; color: #8a1f1f; padding: .6rem; border-radius: 8px; }
.hosted .muted, .hosted .local { color: #6b6b7d; font-size: .9rem; }
.hosted .local { text-align: center; margin-top: 1.4rem; font-size: .8rem; }
.hosted .idp { display: block; text-align: center; border: 1px solid #c9c9d4;
  border-radius: 8px; padding: .6rem; margin-top: .6rem; text-decoration: none; color: #1c1c28; }
</style>
