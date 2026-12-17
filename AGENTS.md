# AGENTS.md — règles de travail Gognito

Clone de Cognito en Go, développement local uniquement. Nicolas est le
décideur final.

## Workflow par tâche

1. **Analyse** — marquer la tâche en cours sur le kanban dès cette étape
   (`python3 scripts/kanban.py demarrer <ID>`).
2. **Implémentation** — specs/ADR/kanban mis à jour dans le même
   changement que le code.
3. **Tests** — écriture puis lancement ; boucle correction + relance
   jusqu'au vert (`bash scripts/test.sh`).
4. **Terminer la tâche** sur le kanban
   (`python3 scripts/kanban.py terminer <ID>`).
5. **Commit + push** sur la branche de phase, ID de tâche dans le message.
6. Tâche suivante.

## Branches et PR

- **Une branche et une PR par phase** : `phase-<n>-<slug>` depuis `main`
  à jour.
- **Merge réservé à Nicolas** ; ne jamais merger ni pousser directement
  sur `main` (sauf demande explicite de Nicolas pour un envoi précis).
- Chaque description de PR explique **comment tester manuellement**,
  étape par étape.
- Prévenir Nicolas dès la création de la PR et attendre sa
  validation/merge avant de commencer la phase suivante.
- Vérifier la CI et les commentaires de revue avant d'annoncer « prêt ».

## Conventions

- Versionnement : fichier racine `VERSION` uniquement, pas de tag manuel.
- Messages de commit : `<type>: <résumé> (<ID de tâche>)`, ex.
  `feat: squelette HTTP healthz (P0-L2-F01-T2)`.
- Scripts invoqués via `bash scripts/…` (le bit exécutable peut se
  perdre lors des envois).
- « Terminé » = vérifié en conditions réelles (binaire lancé, IHM servie,
  test vert), jamais un modèle seul.
- Le connecteur GitHub ne transporte que du texte : les binaires
  (captures PNG) sont poussés par Nicolas ; donner leur arborescence.
- CI active dans `.github/workflows/ci.yml` (posée par Nicolas le
  2026-12-17, commit `da60f18`). Le connecteur ne peut pas pousser
  `.github/workflows/` (permission absente) : exclure ce chemin des
  snapshot pushes et demander à Nicolas toute modification de CI.
