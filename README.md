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

Le sélecteur propose les modes Clair, Système et Sombre. Par défaut, le site suit les changements de thème du système. Le choix est enregistré dans `localStorage` sous la clé `gognito.theme`.

- Clair — [Ordinateur](screenshots/1440.png) · [Mobile](screenshots/390.png)
- Sombre — [Ordinateur](screenshots/1440-dark.png) · [Mobile](screenshots/390-dark.png)

![Accueil du site Gognito](screenshots/1440.png)

## Tests

Avec Node.js 24, après `npm ci`, installez Chromium via `npx playwright install --with-deps chromium`. Vous pouvez aussi définir `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH` pour utiliser un Chromium déjà installé.

- `npm test` lance les tests unitaires, les tests Vue Test Utils et le rendu serveur Astro.
- `npm run coverage` impose 100 % des lignes, instructions, fonctions et branches par fichier source JS, TS, Vue et Astro dans `src/`. Le rapport V8 se trouve dans `coverage/index.html`. Le CSS et la qualité visuelle ne sont pas mesurés par ces pourcentages.
- `npm run build && npm run e2e` teste la version statique à la racine du site avec Playwright. Le port 4337 doit être libre. Les tests vérifient la navigation, les commandes, le presse-papiers et le comportement à six largeurs de 320 à 1 440 px. Ils ne lancent pas les commandes copiées.
- `npm run ci` enchaîne le contrôle TypeScript, la couverture, la compilation et Playwright. GitHub Actions exécute ces étapes avec le chemin du dépôt pour chaque push ou pull request ciblant `website` et conserve les rapports pendant sept jours.

## GitHub Pages

Dans **Settings → Pages → Build and deployment → Source**, sélectionnez **GitHub Actions**. Si les déploiements de l’environnement `github-pages` sont restreints, autorisez la branche `website`.

Chaque push sur `website` publie sur https://nicolachoquet06250.github.io/Gognito/ après validation. Les pull requests ciblant cette branche exécutent les contrôles sans déployer. Le workflow transmet directement le dossier `dist/` testé à GitHub Pages, sans commit des fichiers générés ni branche de publication.

Pour reproduire la compilation et les tests navigateur au chemin du dépôt après installation des dépendances et de Chromium, lancez les commandes suivantes.

```sh
BASE_PATH=/Gognito/ npm run build
BASE_PATH=/Gognito/ npm run e2e
```

## Référencement et partage

Le composant `src/components/Seo.astro` produit les URL canoniques, les balises Open Graph et X ainsi que les données structurées JSON-LD. Pour une nouvelle page, prévoyez un titre, une description et un PNG de 1 200 × 630 pixels dans `public/og/` au chemin de la page, par exemple `og/docker.png`. L’accueil utilise `og/accueil.png`. Complétez aussi le test `tests/e2e/seo.spec.ts`.

Astro génère le [sitemap](https://nicolachoquet06250.github.io/Gognito/sitemap-index.xml) et le [fichier robots.txt du projet](https://nicolachoquet06250.github.io/Gognito/robots.txt) à chaque compilation. La configuration `site` définit le domaine et `BASE_PATH` le sous-répertoire publié.

Les robots consultent `/robots.txt` à la racine du domaine. Cette branche publie uniquement sous `/Gognito/`. Pour annoncer le sitemap à la racine, ajoutez la ligne suivante au fichier du domaine en préservant les règles des autres projets.

```text
Sitemap: https://nicolachoquet06250.github.io/Gognito/sitemap-index.xml
```
