// Conformité externe — openid-client v6 (panva)
//
// Parcours OIDC complet contre un Gognito lancé avec le seed d'exemple :
//   1. discovery OIDC du pool (openid-client valide le document)
//   2. authorization code + PKCE S256 : buildAuthorizationUrl, puis suivi
//      HTTP du login hébergé (/oauth2/authorize -> /login -> callback)
//      avec cookies de session, comme un navigateur
//   3. authorizationCodeGrant (échange du code, validation de l'ID token
//      par openid-client : signature JWKS, iss, aud, nonce, state)
//   4. fetchUserInfo
//
// Le client OAuth du seed (callback http://localhost:3000/callback, flows
// code+implicit) est compatible : aucun pool/client supplémentaire créé.
// Le callback n'est jamais appelé en HTTP, seule son URL (avec code+state)
// est remise à authorizationCodeGrant, comme le ferait l'application.
//
// Prérequis : binaire lancé avec le seed d'exemple (voir README.md).
// Variables : GOGNITO_ENDPOINT (défaut http://127.0.0.1:9229),
//             GOGNITO_SEED, GOGNITO_USERNAME (défaut marie@exemple.fr)
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import * as client from 'openid-client';

const endpoint = (process.env.GOGNITO_ENDPOINT ?? 'http://127.0.0.1:9229').replace(/\/$/, '');
const username = process.env.GOGNITO_USERNAME ?? 'marie@exemple.fr';
const seedPath =
  process.env.GOGNITO_SEED ??
  join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'cognito-seed.exemple.yaml');

function lireSeed(chemin, user) {
  const texte = readFileSync(chemin, 'utf8');
  const poolId = texte.match(/^\s*-\s*id:\s*(\S+)\s*$/m)?.[1];
  const clientId = texte.match(/clients:\s*\n\s*-\s*id:\s*(\S+)/)?.[1];
  const clientSecret = texte.match(/^\s*secret:\s*(\S+)\s*$/m)?.[1];
  const redirectUri = texte.match(/callbackUrls:\s*\["([^"]+)"\]/)?.[1];
  const blocUser = texte.split(`email: ${user}`)[1] ?? '';
  const password = blocUser.match(/^\s*password:\s*(\S+)\s*$/m)?.[1];
  if (!poolId || !clientId || !redirectUri || !password) {
    throw new Error(`seed illisible (${chemin}) : pool/client/callback/mot de passe introuvables`);
  }
  return { poolId, clientId, clientSecret, redirectUri, password };
}

function assert(condition, message) {
  if (!condition) throw new Error(`ASSERTION ÉCHOUÉE : ${message}`);
  console.log(`  ok - ${message}`);
}

// Mini navigateur : suit les redirections à la main, conserve les cookies,
// et remplit le formulaire de login hébergé quand il apparaît.
async function suivreLoginHeberge(urlAutorisation, redirectUri, identifiants) {
  const cookies = new Map();
  const entetes = () =>
    cookies.size
      ? { Cookie: [...cookies].map(([k, v]) => `${k}=${v}`).join('; ') }
      : {};
  const memoriserCookies = (reponse) => {
    for (const brut of reponse.headers.getSetCookie?.() ?? []) {
      const [paire] = brut.split(';');
      const i = paire.indexOf('=');
      if (i > 0) cookies.set(paire.slice(0, i).trim(), paire.slice(i + 1).trim());
    }
  };

  let url = urlAutorisation;
  for (let etape = 0; etape < 10; etape++) {
    const reponse = await fetch(url, { redirect: 'manual', headers: entetes() });
    memoriserCookies(reponse);
    const location = reponse.headers.get('location');
    if (reponse.status >= 300 && reponse.status < 400 && location) {
      const cible = new URL(location, url);
      if (cible.href.startsWith(redirectUri)) return cible; // retour application
      url = cible;
      continue;
    }
    if (reponse.status === 200 && url.pathname.endsWith('/login')) {
      // Page hébergée : on POSTe le formulaire comme un navigateur
      // (champs client_id + oauth repris de l'URL, username/password saisis).
      const corps = new URLSearchParams({
        client_id: url.searchParams.get('client_id') ?? identifiants.clientId,
        oauth: url.searchParams.get('oauth') ?? '',
        username: identifiants.username,
        password: identifiants.password,
      });
      const post = await fetch(new URL('/login', url), {
        method: 'POST',
        redirect: 'manual',
        headers: { ...entetes(), 'Content-Type': 'application/x-www-form-urlencoded' },
        body: corps,
      });
      memoriserCookies(post);
      const retour = post.headers.get('location');
      assert(
        post.status >= 300 && post.status < 400 && retour,
        `POST /login hébergé -> ${post.status} (session posée : ${cookies.size} cookie(s))`,
      );
      url = new URL(retour, url);
      continue;
    }
    throw new Error(`étape inattendue : HTTP ${reponse.status} sur ${url}`);
  }
  throw new Error('trop de redirections pendant le login hébergé');
}

const seed = lireSeed(seedPath, username);
const issuer = new URL(`${endpoint}/${seed.poolId}`);
console.log(
  `[openid-client] issuer=${issuer.href} client=${seed.clientId} redirect=${seed.redirectUri}`,
);

// 1. Discovery (allowInsecureRequests : Gognito local est en HTTP, assumé).
const config = await client.discovery(issuer, seed.clientId, seed.clientSecret, undefined, {
  execute: [client.allowInsecureRequests],
});
const meta = config.serverMetadata();
assert(meta.issuer === issuer.href.replace(/\/$/, ''), `discovery validée, issuer=${meta.issuer}`);
assert(
  meta.code_challenge_methods_supported?.includes('S256'),
  'PKCE S256 annoncé dans le discovery',
);

// 2. Authorization code + PKCE via le login hébergé.
const codeVerifier = client.randomPKCECodeVerifier();
const codeChallenge = await client.calculatePKCECodeChallenge(codeVerifier);
const state = client.randomState();
const nonce = client.randomNonce();
const urlAutorisation = client.buildAuthorizationUrl(config, {
  redirect_uri: seed.redirectUri,
  scope: 'openid profile email',
  code_challenge: codeChallenge,
  code_challenge_method: 'S256',
  state,
  nonce,
});
const callback = await suivreLoginHeberge(urlAutorisation, seed.redirectUri, {
  clientId: seed.clientId,
  username,
  password: seed.password,
});
assert(callback.searchParams.get('code'), 'code d’autorisation reçu sur le callback');
assert(callback.searchParams.get('state') === state, 'state renvoyé à l’identique');

// 3. Échange du code (openid-client valide l’ID token : JWKS, iss, aud, nonce).
const tokens = await client.authorizationCodeGrant(config, callback, {
  pkceCodeVerifier: codeVerifier,
  expectedState: state,
  expectedNonce: nonce,
});
assert(tokens.access_token && tokens.id_token, 'access_token + id_token reçus');
const claims = tokens.claims();
assert(claims.email === username, `ID token validé par openid-client, email=${claims.email}`);
assert(claims.nonce === nonce, 'nonce vérifié dans l’ID token');

// 4. UserInfo.
const userinfo = await client.fetchUserInfo(config, tokens.access_token, claims.sub);
assert(userinfo.sub === claims.sub, `userInfo sub cohérent (${userinfo.sub})`);
assert(userinfo.email === username, `userInfo email=${userinfo.email}`);

console.log('[openid-client] SUCCÈS : discovery + code/PKCE (login hébergé) + token + userInfo');
