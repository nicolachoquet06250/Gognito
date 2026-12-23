---
layout: ../layouts/Guide.astro
title: Guide Docker
description: Lancez Gognito avec les données d’exemple, puis vérifiez l’image et la persistance de la base locale.
---

Exécutez les commandes depuis la racine des sources de Gognito. Pour les récupérer, suivez le [guide d’intégration](../guide-integration/).

## Lancer avec Docker Compose

```bash
docker compose -f compose.exemple.yml up --build
```

La console écoute sur `http://localhost:9229/ui/` et Mailpit sur `http://localhost:8025`. Les codes de confirmation et de réinitialisation apparaissent dans la console, les journaux du conteneur et Mailpit. Le volume nommé conserve la base SQLite après redémarrage.

## Lancer une instance éphémère

```bash
docker run --rm -p 127.0.0.1:9229:9229 \
  -e COGNITO_LOCAL_DB=:memory: \
  -e COGNITO_LOCAL_SEED=/seed/cognito-seed.yaml \
  -v "$PWD/cognito-seed.exemple.yaml:/seed/cognito-seed.yaml:ro" \
  ghcr.io/nicolachoquet06250/gognito:latest
```

Les modifications en mémoire disparaissent à l’arrêt. Cette commande utilise la livraison des codes par journaux et console. Vérifiez le démarrage avec `curl http://localhost:9229/healthz`.

## Construire l’image

```bash
bash scripts/docker.sh
bash scripts/docker.sh --multiarch
```

La première commande crée une image locale. La seconde vérifie la compilation pour Linux amd64 et arm64 avec Docker Buildx. Installez QEMU si votre machine doit émuler une architecture. Le résultat multiarchitecture reste dans le cache Buildx.

## Tester l’image

```bash
bash scripts/test-docker.sh
```

Le script requiert Docker et Python 3. Il vérifie notamment le démarrage, la persistance et la taille de l’image. La limite par défaut est de 40 Mio. Le code de sortie 3 indique que Docker est indisponible et que les tests n’ont pas été exécutés.

L’image utilise une base `scratch` sans shell. Pour diagnostiquer un problème, consultez la console et les journaux avec `docker logs <conteneur>`.
