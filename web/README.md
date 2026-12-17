# Maquette IHM — Vue 3

Maquette navigable de la console locale (SPEC-13), codée en **Vue 3 +
TypeScript + Vite**, avec données d'exemple et aucun appel réseau.

Écrans : vue d'ensemble, groupes d'utilisateurs et applications,
utilisateurs (recherche, filtres, fiche, création), groupes, codes
locaux, testeur de connexion (mot de passe → challenge TOTP → jetons
décodés), seed, réglages locaux. Thèmes clair et sombre, responsive.

## Lancer

```bash
npm install
npm run dev      # développement, rechargement à chaud
npm run build    # produit dist/, embarquable tel quel par go:embed
npm run preview  # prévisualiser le build
```

Dans le produit final, le binaire Go servira ces assets sur `/ui/` via
`go:embed` et l'IHM consommera l'API interne `/_ui/api/*` (ADR-0013).
Ici, `src/data.ts` tient lieu de données d'exemple.
