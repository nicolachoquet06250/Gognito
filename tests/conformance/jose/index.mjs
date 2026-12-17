// Conformité externe — jose (panva/jose v6)
//
// Parcours réel contre un Gognito lancé avec le seed d'exemple :
//   1. InitiateAuth USER_PASSWORD_AUTH (compte seed sans MFA) avec SECRET_HASH
//   2. discovery OIDC du pool -> issuer + jwks_uri
//   3. createRemoteJWKSet + jwtVerify sur l'ID token (issuer + audience)
//      et sur l'access token (issuer ; audience = client_id, comme Cognito)
//   4. un token altéré (payload modifié) doit être rejeté
//
// Prérequis : binaire lancé, ex.
//   COGNITO_LOCAL_DB=:memory: COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml ./bin/gognito
// Variables : GOGNITO_ENDPOINT (défaut http://127.0.0.1:9229),
//             GOGNITO_SEED (défaut ../../../cognito-seed.exemple.yaml),
//             GOGNITO_USERNAME (défaut marie@exemple.fr, compte seed sans MFA)
import { createHmac } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRemoteJWKSet, jwtVerify } from 'jose';

const endpoint = (process.env.GOGNITO_ENDPOINT ?? 'http://127.0.0.1:9229').replace(/\/$/, '');
const username = process.env.GOGNITO_USERNAME ?? 'marie@exemple.fr';
const seedPath =
  process.env.GOGNITO_SEED ??
  join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'cognito-seed.exemple.yaml');

// Lecture minimale du seed d'exemple (pool, client, secret, mot de passe du
// compte) : aucun identifiant n'est codé en dur dans ce test.
function lireSeed(chemin, user) {
  const texte = readFileSync(chemin, 'utf8');
  const poolId = texte.match(/^\s*-\s*id:\s*(\S+)\s*$/m)?.[1];
  const clientId = texte.match(/clients:\s*\n\s*-\s*id:\s*(\S+)/)?.[1];
  const clientSecret = texte.match(/^\s*secret:\s*(\S+)\s*$/m)?.[1];
  const blocUser = texte.split(`email: ${user}`)[1] ?? '';
  const password = blocUser.match(/^\s*password:\s*(\S+)\s*$/m)?.[1];
  if (!poolId || !clientId || !password) {
    throw new Error(`seed illisible (${chemin}) : pool/client/mot de passe introuvables`);
  }
  return { poolId, clientId, clientSecret, password };
}

async function appelCognito(operation, corps) {
  const reponse = await fetch(`${endpoint}/`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/x-amz-json-1.1',
      'X-Amz-Target': `AWSCognitoIdentityProviderService.${operation}`,
    },
    body: JSON.stringify(corps),
  });
  const json = await reponse.json().catch(() => ({}));
  if (!reponse.ok) {
    throw new Error(`${operation} -> HTTP ${reponse.status} ${JSON.stringify(json)}`);
  }
  return json;
}

function assert(condition, message) {
  if (!condition) throw new Error(`ASSERTION ÉCHOUÉE : ${message}`);
  console.log(`  ok - ${message}`);
}

const { poolId, clientId, clientSecret, password } = lireSeed(seedPath, username);
console.log(`[jose] endpoint=${endpoint} pool=${poolId} client=${clientId} user=${username}`);

// 1. Login réel (SECRET_HASH si le client du seed a un secret, comme AWS).
const authParams = { USERNAME: username, PASSWORD: password };
if (clientSecret) {
  authParams.SECRET_HASH = createHmac('sha256', clientSecret)
    .update(username + clientId)
    .digest('base64');
}
const auth = await appelCognito('InitiateAuth', {
  AuthFlow: 'USER_PASSWORD_AUTH',
  ClientId: clientId,
  AuthParameters: authParams,
});
const resultat = auth.AuthenticationResult;
assert(resultat?.IdToken && resultat?.AccessToken, 'InitiateAuth renvoie IdToken + AccessToken');
assert(!auth.ChallengeName, 'aucun challenge MFA pour ce compte seed');

// 2. Discovery OIDC -> issuer + jwks_uri (source de vérité, pas de reconstruction).
const discovery = await (
  await fetch(`${endpoint}/${poolId}/.well-known/openid-configuration`)
).json();
assert(discovery.issuer && discovery.jwks_uri, `discovery : issuer=${discovery.issuer}`);
const JWKS = createRemoteJWKSet(new URL(discovery.jwks_uri));

// 3. Vérification cryptographique des deux tokens.
const id = await jwtVerify(resultat.IdToken, JWKS, {
  issuer: discovery.issuer,
  audience: clientId,
});
assert(id.protectedHeader.alg === 'RS256', `ID token signé RS256 (kid=${id.protectedHeader.kid})`);
assert(id.payload.token_use === 'id', 'ID token token_use=id');
assert(id.payload.email === username, `ID token email=${id.payload.email}`);
assert(typeof id.payload.sub === 'string' && id.payload.sub.length > 0, 'ID token sub présent');

const access = await jwtVerify(resultat.AccessToken, JWKS, { issuer: discovery.issuer });
assert(access.payload.token_use === 'access', 'access token token_use=access');
assert(
  access.payload.client_id === clientId,
  `access token client_id=${access.payload.client_id} (pas d'aud, comme Cognito)`,
);
assert(access.payload.sub === id.payload.sub, 'sub cohérent entre ID et access token');

// 4. Token altéré : payload modifié sans re-signature -> rejet obligatoire.
const [h, p, s] = resultat.IdToken.split('.');
const payloadAltere = Buffer.from(
  JSON.stringify({ ...id.payload, email: 'attaquant@exemple.fr' }),
).toString('base64url');
let rejete = false;
try {
  await jwtVerify(`${h}.${payloadAltere}.${s}`, JWKS, {
    issuer: discovery.issuer,
    audience: clientId,
  });
} catch (err) {
  rejete = true;
  console.log(`  ok - token altéré rejeté (${err.code ?? err.name} : ${err.message})`);
}
assert(rejete, 'le token altéré doit être rejeté');

// 5. Mauvaise audience -> rejet aussi.
let rejeteAud = false;
try {
  await jwtVerify(resultat.IdToken, JWKS, { issuer: discovery.issuer, audience: 'autre-client' });
} catch {
  rejeteAud = true;
}
assert(rejeteAud, 'audience incorrecte rejetée');

console.log('[jose] SUCCÈS : login réel + jwtVerify (JWKS distant) + rejets conformes');
