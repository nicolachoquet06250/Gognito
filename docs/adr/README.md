# Décisions d'architecture (ADR)

Chaque ADR : contexte, décision, diagramme Mermaid, alternatives
écartées, conséquences. Statuts : **Décidé** (par Nicolas) ou
**Proposé** (à valider). Un ADR accepté n'est jamais réécrit : une
nouvelle décision le remplace et le référence.

| ADR | Décision | Statut |
|---|---|---|
| [ADR-0001](ADR-0001-go-stdlib-binaire-unique.md) | Go, bibliothèque standard d'abord, binaire unique | Décidé |
| [ADR-0002](ADR-0002-compatibilite-filaire-aws-json.md) | Compatibilité filaire AWS JSON 1.1 stricte | Décidé |
| [ADR-0003](ADR-0003-stockage-sqlite.md) | Stockage SQLite fichier unique, mode éphémère | Décidé |
| [ADR-0004](ADR-0004-jetons-jwt-rs256-jwks.md) | JWT RS256 par pool, JWKS local, émetteur local | Décidé |
| [ADR-0005](ADR-0005-sessions-challenges-refresh-revocation.md) | Sessions de challenge et refresh tokens opaques révocables | Décidé |
| [ADR-0006](ADR-0006-seed-declaratif-yaml.md) | Seed déclaratif YAML idempotent | Décidé |
| [ADR-0007](ADR-0007-codes-locaux-mailpit-logs.md) | Codes livrés en local : logs, Mailpit, `/_dev` optionnel | Décidé |
| [ADR-0008](ADR-0008-docker-image-scratch-compose.md) | Image Docker scratch, compose d'exemple, port 9229 | Décidé |
| [ADR-0009](ADR-0009-auth-admin-locale-sans-iam.md) | Appels admin SigV4 acceptés, non vérifiés par défaut | Décidé |
| [ADR-0010](ADR-0010-perimetre-user-pools-dabord.md) | User Pools d'abord ; Identity Pools / Hosted UI en phase 4 | Décidé |
| [ADR-0011](ADR-0011-architecture-modulaire-operations.md) | Architecture modulaire : protocole → domaine → stockage | Décidé |
| [ADR-0012](ADR-0012-secrets-hachage-chiffrement.md) | Argon2id, secrets chiffrés/hachés au repos | Décidé |
| [ADR-0013](ADR-0013-ihm-vue3-embarquee-go-embed.md) | IHM Vue 3 embarquée dans le binaire via go:embed | Décidé |
| [ADR-0014](ADR-0014-catalogue-outils-partage-mcp-webmcp.md) | Catalogue d'outils unique partagé MCP / WebMCP | Décidé |
