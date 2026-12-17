# Contribuer

Projet personnel de Nicolas Choquet (décideur final), licence MIT.
Les règles complètes sont dans [AGENTS.md](AGENTS.md) ; l'essentiel :

- **Une branche et une PR par phase** (`phase-<n>-<slug>`), merge
  réservé à Nicolas.
- Planification dans `planification/` (phases, lots, fonctionnalités,
  tâches), kanban à jour à chaque tâche :
  `python3 scripts/kanban.py demarrer|terminer|rouvrir <ID>`.
- « Terminé » = vérifié en conditions réelles (binaire lancé, IHM
  servie, test vert), jamais un modèle seul.
- Scripts invoqués via `bash scripts/…` :
  `build.sh` (front + binaire), `test.sh` (vet, tests Go, typecheck
  et tests IHM, liens docs), `docker.sh`, `release.sh`.
- Versionnement : fichier racine `VERSION` uniquement ; les tags et
  la publication des releases sont manuels.
- Specs et ADR dans `docs/`, avec diagrammes Mermaid quand ils
  aident ; documentation et libellés IHM en français d'abord (EN en
  option), langage humain d'abord, terme AWS en sous-titre.
- Fidélité d'abord : erreurs AWS exactes, comportements prouvés
  contre de vraies bibliothèques clientes (`tests/conformance/`),
  écarts consignés honnêtement dans SPEC-11 et le README.
