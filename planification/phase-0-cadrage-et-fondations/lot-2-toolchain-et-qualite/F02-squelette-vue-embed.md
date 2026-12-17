# P0-L2-F02 — Squelette Vue 3 embarqué via go:embed

- **Priorité** : Critique
- **Rang global d'implémentation** : n°4/83
- **Phase** : 0 — Cadrage et fondations · **Lot** : 2 — Toolchain et qualité
- **Références** : [SPEC-13](../../../docs/specs/SPEC-13-ihm-web.md), [ADR-0013](../../../docs/adr/ADR-0013-ihm-vue3-embarquee-go-embed.md)
- **Statut** : À faire

## Objectif

Prouver la chaîne Vue 3 + Vite → dist → go:embed → /ui/ sans Node à l'exécution.

## Tâches

- [ ] P0-L2-F02-T1 (Critique) — Initialiser web/ : Vue 3 + TypeScript + Vite, Vue Router, page d'accueil IHM minimale
- [ ] P0-L2-F02-T2 (Critique) — Brancher go:embed sur web/dist, service /ui/ avec fallback SPA et cache des assets hashés
- [ ] P0-L2-F02-T3 (Critique) — Proxy Vite dev vers le binaire Go pour le rechargement à chaud
- [ ] P0-L2-F02-T4 (Critique) — Vérifier qu'un binaire construit seul sert l'IHM sans Node ni fichier externe

## Critère de fin

Un seul binaire sert /ui/ ; le dev front recharge à chaud.
