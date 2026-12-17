package domaine

// WebAuthn/passkeys phase 4 — vérification réelle avec la stdlib :
// décodage CBOR maison, clés COSE EC2 (P-256), RSA et OKP (Ed25519),
// attestation "none" et "packed" (self-attestation et x5c), assertion
// signée vérifiée, compteur de signature suivi. Limites documentées :
// pas de validation de chaîne de confiance FIDO/MDS, pas d'attestation
// tpm/android-key/apple.

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"time"
)

// --- CBOR minimal (décodage) ---

type lecteurCBOR struct {
	b   []byte
	pos int
}

func decoderCBOR(b []byte) (any, error) {
	l := &lecteurCBOR{b: b}
	v, err := l.valeur()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (l *lecteurCBOR) octet() (byte, error) {
	if l.pos >= len(l.b) {
		return 0, fmt.Errorf("CBOR tronqué")
	}
	c := l.b[l.pos]
	l.pos++
	return c, nil
}

func (l *lecteurCBOR) argument(info byte) (uint64, error) {
	switch {
	case info < 24:
		return uint64(info), nil
	case info == 24:
		c, err := l.octet()
		return uint64(c), err
	case info == 25:
		if l.pos+2 > len(l.b) {
			return 0, fmt.Errorf("CBOR tronqué")
		}
		v := binary.BigEndian.Uint16(l.b[l.pos:])
		l.pos += 2
		return uint64(v), nil
	case info == 26:
		if l.pos+4 > len(l.b) {
			return 0, fmt.Errorf("CBOR tronqué")
		}
		v := binary.BigEndian.Uint32(l.b[l.pos:])
		l.pos += 4
		return uint64(v), nil
	case info == 27:
		if l.pos+8 > len(l.b) {
			return 0, fmt.Errorf("CBOR tronqué")
		}
		v := binary.BigEndian.Uint64(l.b[l.pos:])
		l.pos += 8
		return v, nil
	}
	return 0, fmt.Errorf("CBOR : longueur indéfinie non supportée")
}

func (l *lecteurCBOR) valeur() (any, error) {
	c, err := l.octet()
	if err != nil {
		return nil, err
	}
	majeur, info := c>>5, c&0x1f
	switch majeur {
	case 0:
		n, err := l.argument(info)
		return int64(n), err
	case 1:
		n, err := l.argument(info)
		return -1 - int64(n), err
	case 2, 3:
		n, err := l.argument(info)
		if err != nil {
			return nil, err
		}
		if l.pos+int(n) > len(l.b) {
			return nil, fmt.Errorf("CBOR tronqué")
		}
		brut := l.b[l.pos : l.pos+int(n)]
		l.pos += int(n)
		if majeur == 2 {
			return append([]byte{}, brut...), nil
		}
		return string(brut), nil
	case 4:
		n, err := l.argument(info)
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, n)
		for i := uint64(0); i < n; i++ {
			v, err := l.valeur()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 5:
		n, err := l.argument(info)
		if err != nil {
			return nil, err
		}
		out := map[any]any{}
		for i := uint64(0); i < n; i++ {
			k, err := l.valeur()
			if err != nil {
				return nil, err
			}
			v, err := l.valeur()
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		return out, nil
	case 7:
		switch info {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22:
			return nil, nil
		case 25, 26, 27:
			// Flottants : consommés, valeur approchée (non utilisés ici).
			_, err := l.argument(info)
			return float64(0), err
		}
		return nil, fmt.Errorf("CBOR : valeur simple %d non supportée", info)
	}
	return nil, fmt.Errorf("CBOR : type majeur %d non supporté", majeur)
}

// --- Clés COSE ---

func cleCOSE(brut []byte) (crypto.PublicKey, int64, error) {
	v, err := decoderCBOR(brut)
	if err != nil {
		return nil, 0, err
	}
	m, ok := v.(map[any]any)
	if !ok {
		return nil, 0, fmt.Errorf("clé COSE invalide")
	}
	kty, _ := m[int64(1)].(int64)
	alg, _ := m[int64(3)].(int64)
	switch kty {
	case 2: // EC2
		x, _ := m[int64(-2)].([]byte)
		y, _ := m[int64(-3)].([]byte)
		if len(x) == 0 || len(y) == 0 {
			return nil, 0, fmt.Errorf("clé EC2 incomplète")
		}
		return &ecdsa.PublicKey{Curve: elliptic.P256(),
			X: new(big.Int).SetBytes(x), Y: new(big.Int).SetBytes(y)}, alg, nil
	case 3: // RSA
		n, _ := m[int64(-1)].([]byte)
		e, _ := m[int64(-2)].([]byte)
		if len(n) == 0 || len(e) == 0 {
			return nil, 0, fmt.Errorf("clé RSA incomplète")
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(n),
			E: int(new(big.Int).SetBytes(e).Int64())}, alg, nil
	case 1: // OKP Ed25519
		x, _ := m[int64(-2)].([]byte)
		if len(x) != ed25519.PublicKeySize {
			return nil, 0, fmt.Errorf("clé OKP incomplète")
		}
		return ed25519.PublicKey(x), alg, nil
	}
	return nil, 0, fmt.Errorf("type de clé COSE %d non supporté", kty)
}

func verifierSignature(cle crypto.PublicKey, message, signature []byte) bool {
	h := sha256.Sum256(message)
	switch pub := cle.(type) {
	case *ecdsa.PublicKey:
		return ecdsa.VerifyASN1(pub, h[:], signature)
	case *rsa.PublicKey:
		return rsa.VerifyPKCS1v15(pub, crypto.SHA256, h[:], signature) == nil
	case ed25519.PublicKey:
		return ed25519.Verify(pub, message, signature)
	}
	return false
}

// --- Credentials stockées ---

type CredentialWebAuthn struct {
	ID         string    `json:"id"` // base64url
	PoolID     string    `json:"poolId"`
	Sub        string    `json:"sub"`
	Name       string    `json:"name,omitempty"`
	CleCOSE    string    `json:"cleCose"` // base64url du CBOR
	SignCount  uint32    `json:"signCount"`
	Transports []string  `json:"transports,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	LastUsedAt time.Time `json:"lastUsedAt,omitempty"`
}

const kindWebAuthn = "webauthn-credential"
const kindWebAuthnAttente = "webauthn-attente"

type attenteWebAuthn struct {
	Sub       string    `json:"sub"`
	Challenge string    `json:"challenge"` // base64url
	ExpiresAt time.Time `json:"expiresAt"`
}

func (s *Service) rpID() string {
	u, err := url.Parse(s.Endpoint)
	if err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return "localhost"
}

func (s *Service) ListWebAuthnCredentials(u *Utilisateur) ([]*CredentialWebAuthn, error) {
	tous, err := listObjets[CredentialWebAuthn](s, kindWebAuthn, u.PoolID)
	if err != nil {
		return nil, err
	}
	var out []*CredentialWebAuthn
	for _, c := range tous {
		if c.Sub == u.Sub {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *Service) DeleteWebAuthnCredential(accessToken, credentialID string) error {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return err
	}
	creds, err := s.ListWebAuthnCredentials(u)
	if err != nil {
		return err
	}
	for _, c := range creds {
		if c.ID == credentialID {
			return s.Stockage.DeleteObjet(kindWebAuthn, credentialID)
		}
	}
	return ErrInvalidParam("WebAuthn credential not found")
}

// StartWebAuthnRegistration retourne les options de création (JSON).
func (s *Service) StartWebAuthnRegistration(accessToken string) (string, error) {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return "", err
	}
	challenge, err := s.identifiant(32)
	if err != nil {
		return "", err
	}
	attente := &attenteWebAuthn{Sub: u.Sub, Challenge: challenge,
		ExpiresAt: s.Horloge.Maintenant().Add(5 * time.Minute)}
	if err := s.putObjet(kindWebAuthnAttente, u.Sub, u.PoolID, attente); err != nil {
		return "", err
	}
	existantes, _ := s.ListWebAuthnCredentials(u)
	exclude := []map[string]any{}
	for _, c := range existantes {
		exclude = append(exclude, map[string]any{"type": "public-key", "id": c.ID})
	}
	options := map[string]any{
		"challenge": challenge,
		"rp":        map[string]any{"id": s.rpID(), "name": "Gognito"},
		"user": map[string]any{
			"id":          base64.RawURLEncoding.EncodeToString([]byte(u.Sub)),
			"name":        u.Username,
			"displayName": u.Attributes["name"],
		},
		"pubKeyCredParams": []map[string]any{
			{"type": "public-key", "alg": -7},
			{"type": "public-key", "alg": -8},
			{"type": "public-key", "alg": -257},
		},
		"timeout":            300000,
		"attestation":        "none",
		"excludeCredentials": exclude,
		"authenticatorSelection": map[string]any{
			"residentKey": "preferred", "userVerification": "preferred"},
	}
	brut, _ := json.Marshal(options)
	return string(brut), nil
}

type reponseClientData struct {
	Type      string `json:"type"`
	Challenge string `json:"challenge"`
	Origin    string `json:"origin"`
}

// origineAttendue : l'origine de confiance est exactement celle de
// l'endpoint configuré (schéma + hôte + port). Un autre port localhost
// partage le même RP ID mais est une autre origine : refusé (revue PR #5).
func (s *Service) origineAttendue() string {
	if u, err := url.Parse(s.Endpoint); err == nil && u.Scheme != "" && u.Host != "" {
		return u.Scheme + "://" + u.Host
	}
	return "http://localhost:9229"
}

func (s *Service) analyserClientData(brut []byte, typ, challenge string) error {
	var cd reponseClientData
	if json.Unmarshal(brut, &cd) != nil {
		return ErrInvalidParam("Invalid clientDataJSON")
	}
	if cd.Type != typ {
		return ErrInvalidParam("Invalid clientData type: " + cd.Type)
	}
	if cd.Challenge != challenge {
		return ErrNotAuthorized("WebAuthn challenge mismatch")
	}
	if cd.Origin != s.origineAttendue() {
		return ErrNotAuthorized("WebAuthn origin mismatch: " + cd.Origin)
	}
	return nil
}

// analyserAuthData découpe authenticatorData ; retourne rpIdHash, flags,
// signCount et le reste (attested credential data éventuel).
func analyserAuthData(authData []byte) (rpHash []byte, flags byte, signCount uint32, reste []byte, err error) {
	if len(authData) < 37 {
		return nil, 0, 0, nil, ErrInvalidParam("Authenticator data too short")
	}
	return authData[:32], authData[32], binary.BigEndian.Uint32(authData[33:37]), authData[37:], nil
}

func (s *Service) verifierRP(rpHash []byte) error {
	attendu := sha256.Sum256([]byte(s.rpID()))
	if string(rpHash) != string(attendu[:]) {
		return ErrNotAuthorized("WebAuthn RP ID mismatch")
	}
	return nil
}

// CompleteWebAuthnRegistration vérifie l'attestation (none/packed) et
// enregistre la clé publique COSE.
func (s *Service) CompleteWebAuthnRegistration(accessToken, credentialJSON string) (*CredentialWebAuthn, error) {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return nil, err
	}
	attente, err := getObjet[attenteWebAuthn](s, kindWebAuthnAttente, u.Sub)
	if err != nil {
		return nil, err
	}
	if attente == nil || s.Horloge.Maintenant().After(attente.ExpiresAt) {
		return nil, ErrInvalidParam("No pending WebAuthn registration (call StartWebAuthnRegistration first)")
	}
	var cred struct {
		ID       string `json:"id"`
		RawID    string `json:"rawId"`
		Type     string `json:"type"`
		Response struct {
			ClientDataJSON    string   `json:"clientDataJSON"`
			AttestationObject string   `json:"attestationObject"`
			Transports        []string `json:"transports"`
		} `json:"response"`
	}
	if json.Unmarshal([]byte(credentialJSON), &cred) != nil || cred.Response.AttestationObject == "" {
		return nil, ErrInvalidParam("Invalid WebAuthn credential JSON")
	}
	clientData, err := base64.RawURLEncoding.DecodeString(cred.Response.ClientDataJSON)
	if err != nil {
		// Certains clients émettent du base64url paddé.
		clientData, err = base64.URLEncoding.DecodeString(cred.Response.ClientDataJSON)
		if err != nil {
			return nil, ErrInvalidParam("Invalid clientDataJSON encoding")
		}
	}
	if err := s.analyserClientData(clientData, "webauthn.create", attente.Challenge); err != nil {
		return nil, err
	}
	attBrut, err := base64.RawURLEncoding.DecodeString(cred.Response.AttestationObject)
	if err != nil {
		attBrut, err = base64.URLEncoding.DecodeString(cred.Response.AttestationObject)
		if err != nil {
			return nil, ErrInvalidParam("Invalid attestationObject encoding")
		}
	}
	attV, err := decoderCBOR(attBrut)
	if err != nil {
		return nil, ErrInvalidParam("Invalid attestationObject CBOR: " + err.Error())
	}
	att, ok := attV.(map[any]any)
	if !ok {
		return nil, ErrInvalidParam("Invalid attestationObject")
	}
	format, _ := att["fmt"].(string)
	authData, _ := att["authData"].([]byte)
	rpHash, flags, signCount, reste, err := analyserAuthData(authData)
	if err != nil {
		return nil, err
	}
	if err := s.verifierRP(rpHash); err != nil {
		return nil, err
	}
	if flags&0x01 == 0 {
		return nil, ErrNotAuthorized("User presence not verified")
	}
	if flags&0x40 == 0 || len(reste) < 18 {
		return nil, ErrInvalidParam("Attested credential data missing")
	}
	// AAGUID (16) + longueur credId (2) + credId + clé COSE CBOR.
	longueur := int(binary.BigEndian.Uint16(reste[16:18]))
	if len(reste) < 18+longueur {
		return nil, ErrInvalidParam("Credential ID truncated")
	}
	credID := reste[18 : 18+longueur]
	coseBrut := reste[18+longueur:]
	// La clé COSE est le premier objet CBOR du reste ; on la re-décode
	// pour valider et on stocke les octets tels quels (extensions
	// éventuelles ignorées après la clé).
	lecteur := &lecteurCBOR{b: coseBrut}
	if _, err := lecteur.valeur(); err != nil {
		return nil, ErrInvalidParam("Invalid COSE public key: " + err.Error())
	}
	coseBrut = coseBrut[:lecteur.pos]
	clePub, _, err := cleCOSE(coseBrut)
	if err != nil {
		return nil, ErrInvalidParam(err.Error())
	}
	// Attestation packed : signature sur authData || SHA256(clientData).
	if format == "packed" {
		stmt, _ := att["attStmt"].(map[any]any)
		signature, _ := stmt["sig"].([]byte)
		hashClient := sha256.Sum256(clientData)
		message := append(append([]byte{}, authData...), hashClient[:]...)
		cleVerif := clePub
		if x5c, ok := stmt["x5c"].([]any); ok && len(x5c) > 0 {
			der, _ := x5c[0].([]byte)
			cert, err := x509.ParseCertificate(der)
			if err != nil {
				return nil, ErrInvalidParam("Invalid attestation certificate")
			}
			cleVerif = cert.PublicKey
		}
		if !verifierSignature(cleVerif, message, signature) {
			return nil, ErrNotAuthorized("WebAuthn attestation signature invalid")
		}
	} else if format != "none" && format != "" {
		return nil, ErrInvalidParam("Attestation format " + format + " not supported locally (none/packed only)")
	}
	credential := &CredentialWebAuthn{
		ID: base64.RawURLEncoding.EncodeToString(credID), PoolID: u.PoolID, Sub: u.Sub,
		CleCOSE: base64.RawURLEncoding.EncodeToString(coseBrut), SignCount: signCount,
		Transports: cred.Response.Transports, CreatedAt: s.Horloge.Maintenant()}
	if err := s.putObjet(kindWebAuthn, credential.ID, u.PoolID, credential); err != nil {
		return nil, err
	}
	_ = s.Stockage.DeleteObjet(kindWebAuthnAttente, u.Sub)
	return credential, nil
}

// demarrerAssertionWebAuthn émet le challenge WEB_AUTHN (USER_AUTH).
func (s *Service) demarrerAssertionWebAuthn(u *Utilisateur, client *Client, pool *Pool) (*ResultatAuth, error) {
	creds, err := s.ListWebAuthnCredentials(u)
	if err != nil {
		return nil, err
	}
	if len(creds) == 0 {
		return nil, ErrInvalidParam("No WebAuthn credential enrolled for this user")
	}
	challenge, err := s.identifiant(32)
	if err != nil {
		return nil, err
	}
	allow := []map[string]any{}
	for _, c := range creds {
		allow = append(allow, map[string]any{"type": "public-key", "id": c.ID})
	}
	options := map[string]any{
		"challenge": challenge, "rpId": s.rpID(), "timeout": 300000,
		"allowCredentials": allow, "userVerification": "preferred",
	}
	brut, _ := json.Marshal(options)
	session, err := s.creerSessionEtat(u, client, "WEB_AUTHN",
		map[string]string{"challenge": challenge}, 0)
	if err != nil {
		return nil, err
	}
	return &ResultatAuth{Challenge: "WEB_AUTHN", Session: session,
		Parametres: map[string]string{
			"CREDENTIAL_REQUEST_OPTIONS": string(brut), "USER_ID_FOR_SRP": u.Username}}, nil
}

// verifierAssertionWebAuthn vérifie la signature d'assertion.
// Réponse attendue : ChallengeResponses["CREDENTIAL"] = JSON du
// PublicKeyCredential (id + response clientDataJSON/authenticatorData/
// signature en base64url), format documenté dans le guide phase 4.
func (s *Service) verifierAssertionWebAuthn(sess *SessionChallenge, u *Utilisateur, reponses map[string]string) error {
	brut := reponses["CREDENTIAL"]
	if brut == "" {
		brut = reponses["ANSWER"]
	}
	var cred struct {
		ID       string `json:"id"`
		Response struct {
			ClientDataJSON    string `json:"clientDataJSON"`
			AuthenticatorData string `json:"authenticatorData"`
			Signature         string `json:"signature"`
		} `json:"response"`
	}
	if json.Unmarshal([]byte(brut), &cred) != nil || cred.ID == "" {
		return ErrInvalidParam("Invalid WebAuthn assertion JSON")
	}
	enregistree, err := getObjet[CredentialWebAuthn](s, kindWebAuthn, cred.ID)
	if err != nil {
		return err
	}
	if enregistree == nil || enregistree.Sub != u.Sub {
		return ErrNotAuthorized("WebAuthn credential not found for this user")
	}
	decoder := func(v string) ([]byte, error) {
		b, err := base64.RawURLEncoding.DecodeString(v)
		if err != nil {
			return base64.URLEncoding.DecodeString(v)
		}
		return b, nil
	}
	clientData, err := decoder(cred.Response.ClientDataJSON)
	if err != nil {
		return ErrInvalidParam("Invalid clientDataJSON encoding")
	}
	if err := s.analyserClientData(clientData, "webauthn.get", sess.Etat["challenge"]); err != nil {
		return err
	}
	authData, err := decoder(cred.Response.AuthenticatorData)
	if err != nil {
		return ErrInvalidParam("Invalid authenticatorData encoding")
	}
	signature, err := decoder(cred.Response.Signature)
	if err != nil {
		return ErrInvalidParam("Invalid signature encoding")
	}
	rpHash, flags, signCount, _, err := analyserAuthData(authData)
	if err != nil {
		return err
	}
	if err := s.verifierRP(rpHash); err != nil {
		return err
	}
	if flags&0x01 == 0 {
		return ErrNotAuthorized("User presence not verified")
	}
	coseBrut, err := base64.RawURLEncoding.DecodeString(enregistree.CleCOSE)
	if err != nil {
		return err
	}
	clePub, _, err := cleCOSE(coseBrut)
	if err != nil {
		return err
	}
	hashClient := sha256.Sum256(clientData)
	message := append(append([]byte{}, authData...), hashClient[:]...)
	if !verifierSignature(clePub, message, signature) {
		return ErrNotAuthorized("WebAuthn assertion signature invalid")
	}
	if signCount != 0 && enregistree.SignCount != 0 && signCount <= enregistree.SignCount {
		return ErrNotAuthorized("WebAuthn sign count regression (possible cloned authenticator)")
	}
	enregistree.SignCount = signCount
	enregistree.LastUsedAt = s.Horloge.Maintenant()
	_ = s.putObjet(kindWebAuthn, enregistree.ID, u.PoolID, enregistree)
	return nil
}
