# IHM Gognito — Vue 3

Console locale (SPEC-13) en **Vue 3 + TypeScript + Vite**, branchée sur
l'API interne `/_ui/api/*` du binaire Go (données réelles, ADR-0013).
Le design reprend la maquette validée en phase 0.

Écrans : vue d'ensemble, groupes d'utilisateurs et applications,
utilisateurs (recherche, filtres, fiche), groupes, codes locaux
(rafraîchissement automatique), testeur de connexion réel (mot de passe
→ challenge TOTP → jetons décodés), seed, réglages locaux. Thèmes
clair/sombre (préférence système respectée), responsive, états
chargement/erreur/vide.

## Lancer

```bash
# Produit : le binaire Go sert l'IHM sur /ui/ via go:embed
bash ../scripts/build.sh && ../bin/gognito

# Développement front : Vite + proxy vers le binaire Go (9229)
bash ../scripts/dev.sh
```

`src/data.ts` ne contient que les types de l'API interne et l'exemple de
seed affiché dans l'écran Seed. Création de pools/utilisateurs via l'IHM :
phase 2 (API Admin) ; en phase 1, le seed déclare l'état.
