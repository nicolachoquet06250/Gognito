# ADR-0013 — IHM Vue 3 embarquée dans le binaire via go:embed

- **Statut** : Décidé par Nicolas pour Vue 3 intégré au binaire final
  (2026-12-17) ; Proposé pour les modalités ci-dessous
- **Date** : 2026-12-17

## Contexte

Nicolas veut une IHM web **codée en Vue 3**, **intégrée au binaire
final**, moderne et épurée mais complète et humainement compréhensible
(SPEC-13). Le binaire Go unique (ADR-0001) et l'image scratch
(ADR-0008) ne doivent pas être compromis : pas de Node à l'exécution,
pas de serveur statique séparé.

## Décision

- Front **Vue 3 + TypeScript + Vite** (Composition API, Vue Router,
  Pinia si l'état partagé le justifie), développé dans `web/` du dépôt.
- Au build, Vite produit `web/dist/` ; le binaire Go l'embarque avec
  **`go:embed`** et le sert sur `/ui/` : assets hashés en cache long,
  fallback SPA vers `index.html`, compression des réponses.
- L'IHM parle à une **API interne** `/_ui/api/*` (JSON maison, non
  contractuelle) adossée aux services du domaine (ADR-0011) — pas au
  protocole AWS, pour ne pas simuler SigV4 dans le navigateur.
- Node n'existe qu'au **build** (CI / image builder multi-étapes) ;
  l'image finale reste scratch + binaire seul.
- En développement, Vite dev server avec proxy vers le binaire Go local
  pour le rechargement à chaud.

```mermaid
flowchart LR
    subgraph Build["Build (CI / Docker multi-étapes)"]
        VUE["web/ — Vue 3 + TS"] -->|vite build| DIST["web/dist/<br/>assets hashés"]
        DIST -->|go:embed| BIN["Binaire Go unique<br/>API AWS + IHM + seed"]
    end
    subgraph Runtime["Exécution (aucun Node)"]
        BIN -->|POST /| AWS["Protocole Cognito"]
        BIN -->|GET /ui/| UI["IHM Vue 3"]
        BIN -->|/_ui/api/*| API["API interne IHM"]
        UI --> API
    end
    BIN --> IMG["Image scratch"]
```

## Alternatives écartées

- **IHM servie par un conteneur séparé** : contredit « intégrée au
  binaire final » et complique le compose.
- **Templates Go côté serveur** : plus simple, mais Nicolas a décidé
  Vue 3, et la richesse visée (testeur de connexion, décodage JWT,
  recherche instantanée) mérite une vraie SPA.
- **Nuxt** : excellent pour un site, disproportionné pour une console
  locale embarquée ; Vue 3 + Vite suffit.

## Conséquences

- Le build devient en deux temps (front puis Go) : Makefile/CI et
  Dockerfile multi-étapes à prévoir dès la phase 1.
- Taille du binaire augmentée des assets (quelques centaines de Ko
  compressés) : acceptable.
- L'API interne `/_ui/api/*` est une surface d'administration locale :
  mêmes garde-fous que l'API Admin (ADR-0009, SPEC-13 EX-13-16).
