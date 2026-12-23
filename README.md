# Gognito — Site de présentation

Cette branche contient le site statique français, construit avec Astro, Vue et TypeScript. Le [serveur Gognito et sa documentation](https://github.com/nicolachoquet06250/Gognito/tree/main) restent sur `main`.

## Développement

Avec Node.js 24 et npm, exécutez à la racine du dépôt les commandes suivantes.

```sh
npm ci
npm run dev
```

Le site fonctionne indépendamment du serveur Gognito. La commande affichée dans le sélecteur d’installation se copie dans le presse-papiers du navigateur en contexte sécurisé (HTTPS ou localhost).

## Vérification et déploiement

```sh
npm run check
npm run build
npm run preview
```

Publiez le contenu de `dist/` sur un hébergement statique. Pour un hébergement dans un sous-répertoire, utilisez par exemple `BASE_PATH=/Gognito/ npm run build` et la même variable pour la prévisualisation.

## Captures

[Ordinateur](screenshots/1440.png) · [Mobile](screenshots/390.png)

![Accueil du site Gognito](screenshots/1440.png)
