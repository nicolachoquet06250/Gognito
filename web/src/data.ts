// Données d'exemple de la maquette — aucun appel réseau.
// Dans le produit, ces données viendront de l'API interne /_ui/api/*
// servie par le binaire Go (ADR-0011, ADR-0013).

export interface Pool {
  id: string
  name: string
  region: string
  users: number
  groups: number
  clients: number
  mfa: 'OFF' | 'OPTIONAL' | 'ON'
  passwordPolicy: string
  created: string
}

export interface AppClient {
  id: string
  name: string
  pool: string
  hasSecret: boolean
  flows: string[]
  tokenValidity: string
}

export interface User {
  sub: string
  name: string
  email: string
  status: 'Confirmé' | 'À confirmer' | 'Mot de passe temporaire' | 'Désactivé'
  groups: string[]
  mfa: boolean
  created: string
  lastLogin: string
}

export interface Group {
  name: string
  description: string
  precedence: number
  members: number
}

export interface LocalCode {
  id: number
  kind: 'Confirmation' | 'Mot de passe oublié' | 'SMS simulé'
  email: string
  code: string
  expires: string
  used: boolean
}

export const pools: Pool[] = [
  {
    id: 'eu-west-3_ArduinoBlock',
    name: 'arduino-block-studio',
    region: 'eu-west-3',
    users: 128,
    groups: 3,
    clients: 2,
    mfa: 'OPTIONAL',
    passwordPolicy: '8 caractères min., majuscule, minuscule, chiffre',
    created: '17 déc. 2026',
  },
  {
    id: 'eu-west-3_BacASable',
    name: 'bac-a-sable',
    region: 'eu-west-3',
    users: 4,
    groups: 0,
    clients: 1,
    mfa: 'OFF',
    passwordPolicy: '6 caractères min.',
    created: '17 déc. 2026',
  },
]

export const clients: AppClient[] = [
  {
    id: '7f3ka9d2m1x8q4w6e5r0t2y9u1',
    name: 'web',
    pool: 'arduino-block-studio',
    hasSecret: true,
    flows: ['Connexion par mot de passe', 'Rafraîchissement de session'],
    tokenValidity: 'Jetons 60 min · session 30 jours',
  },
  {
    id: '2b8nc4v6z0a3s5d7f9g1h4j6k8',
    name: 'tests-e2e',
    pool: 'arduino-block-studio',
    hasSecret: false,
    flows: ['Connexion par mot de passe', 'Rafraîchissement de session', 'Admin'],
    tokenValidity: 'Jetons 5 min · session 1 jour',
  },
]

export const initialUsers: User[] = [
  { sub: 'a1b2c3d4-…-0001', name: 'Nicolas Choquet', email: 'nicolas@exemple.fr', status: 'Confirmé', groups: ['super-admin'], mfa: true, created: '17 déc. 2026', lastLogin: 'il y a 4 min' },
  { sub: 'a1b2c3d4-…-0002', name: 'Marie Dupont', email: 'marie@exemple.fr', status: 'Confirmé', groups: [], mfa: false, created: '16 déc. 2026', lastLogin: 'il y a 2 h' },
  { sub: 'a1b2c3d4-…-0003', name: 'Sonia Support', email: 'support@exemple.fr', status: 'Confirmé', groups: ['support'], mfa: true, created: '16 déc. 2026', lastLogin: 'hier' },
  { sub: 'a1b2c3d4-…-0004', name: 'Farid Finance', email: 'finance@exemple.fr', status: 'Confirmé', groups: ['finance'], mfa: true, created: '15 déc. 2026', lastLogin: 'hier' },
  { sub: 'a1b2c3d4-…-0005', name: 'Léa Martin', email: 'lea@exemple.fr', status: 'À confirmer', groups: [], mfa: false, created: 'aujourd’hui', lastLogin: 'jamais' },
  { sub: 'a1b2c3d4-…-0006', name: 'Professeur Test', email: 'prof@exemple.fr', status: 'Mot de passe temporaire', groups: [], mfa: false, created: 'aujourd’hui', lastLogin: 'jamais' },
]

export const groups: Group[] = [
  { name: 'super-admin', description: 'Administration complète de la plateforme', precedence: 1, members: 1 },
  { name: 'support', description: 'Aide aux utilisateurs, suspension de comptes', precedence: 10, members: 1 },
  { name: 'finance', description: 'Abonnements, paiements, factures', precedence: 20, members: 1 },
]

export const codes: LocalCode[] = [
  { id: 1, kind: 'Confirmation', email: 'lea@exemple.fr', code: '483920', expires: 'dans 23 h', used: false },
  { id: 2, kind: 'Mot de passe oublié', email: 'marie@exemple.fr', code: '771204', expires: 'dans 42 min', used: false },
  { id: 3, kind: 'Confirmation', email: 'prof@exemple.fr', code: '105833', expires: 'expiré', used: true },
]

export const seedYaml = `pools:
  - name: arduino-block-studio
    region: eu-west-3
    mfa: OPTIONAL
    clients:
      - name: web
        generateSecret: true
    groups: [super-admin, support, finance]
    users:
      - email: nicolas@exemple.fr
        password: "Owner!2026"   # test uniquement
        groups: [super-admin]
        confirmed: true
        totp: true`
