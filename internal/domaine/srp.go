package domaine

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"math/big"
	"strings"
	"time"

	"golang.org/x/crypto/hkdf"
	"io"
)

// SRP Cognito (variante SRP-6a des SDK AWS/Amplify) : groupe 3072 bits
// RFC 5054, g=2, k=H(pad(N)|pad(g)), x=H(pad(salt)|H(poolSuffix+username+":"+password)),
// clé HKDF-SHA256 info "Caldera Derived Key", signature HMAC du bloc secret.
const srpNHex = "FFFFFFFFFFFFFFFFC90FDAA22168C234C4C6628B80DC1CD1" +
	"29024E088A67CC74020BBEA63B139B22514A08798E3404DD" +
	"EF9519B3CD3A431B302B0A6DF25F14374FE1356D6D51C245" +
	"E485B576625E7EC6F44C42E9A637ED6B0BFF5CB6F406B7ED" +
	"EE386BFB5A899FA5AE9F24117C4B1FE649286651ECE45B3D" +
	"C2007CB8A163BF0598DA48361C55D39A69163FA8FD24CF5F" +
	"83655D23DCA3AD961C62F356208552BB9ED529077096966D" +
	"670C354E4ABC9804F1746C08CA18217C32905E462E36CE3B" +
	"E39E772C180E86039B2783A2EC07A28FB5C55DF06F4C52C9" +
	"DE2BCBF6955817183995497CEA956AE515D2261898FA0510" +
	"15728E5A8AAAC42DAD33170D04507A33A85521ABDF1CBA64" +
	"ECFB850458DBEF0A8AEA71575D060C7DB3970F85A6E1E4C7" +
	"ABF5AE8CDB0933D71E8C94E04A25619DCEE3D2261AD2EE6B" +
	"F12FFA06D98A0864D87602733EC86A64521F2B18177B200C" +
	"BBE117577A615D6C770988C0BAD946E208E24FA074E5AB31" +
	"43DB5BFCE0FD108E4B82D120A93AD2CAFFFFFFFFFFFFFFFF"

var (
	srpN, _ = new(big.Int).SetString(srpNHex, 16)
	srpG    = big.NewInt(2)
	srpK    = srpHashInt(srpPad(srpN), srpPad(srpG))
)

// srpPad : encodage "padHex" des SDK (zéro de tête si bit de poids fort).
func srpPad(n *big.Int) []byte {
	b := n.Bytes()
	if len(b) == 0 {
		return []byte{0}
	}
	if b[0]&0x80 != 0 {
		return append([]byte{0}, b...)
	}
	return b
}

func srpHashInt(parties ...[]byte) *big.Int {
	h := sha256.New()
	for _, p := range parties {
		h.Write(p)
	}
	return new(big.Int).SetBytes(h.Sum(nil))
}

func srpPoolSuffix(poolID string) string {
	if i := strings.Index(poolID, "_"); i >= 0 {
		return poolID[i+1:]
	}
	return poolID
}

func srpX(poolID, username, motDePasse string, salt *big.Int) *big.Int {
	interne := sha256.Sum256([]byte(srpPoolSuffix(poolID) + username + ":" + motDePasse))
	return srpHashInt(srpPad(salt), interne[:])
}

// definirMotDePasse hache (Argon2id) et (re)génère le verifier SRP chiffré.
func (s *Service) definirMotDePasse(u *Utilisateur, motDePasse string) error {
	hash, err := HacherMotDePasse(s.Alea, s.argon(), motDePasse)
	if err != nil {
		return err
	}
	saltBrut := make([]byte, 16)
	if err := s.Alea.Remplir(saltBrut); err != nil {
		return err
	}
	salt := new(big.Int).SetBytes(saltBrut)
	x := srpX(u.PoolID, u.Username, motDePasse, salt)
	verifier := new(big.Int).Exp(srpG, x, srpN)
	saltEnc, err := s.Chiffreur.Chiffrer(s.Alea, hex.EncodeToString(saltBrut))
	if err != nil {
		return err
	}
	verEnc, err := s.Chiffreur.Chiffrer(s.Alea, verifier.Text(16))
	if err != nil {
		return err
	}
	u.PasswordHash = hash
	u.SRPSaltEnc = saltEnc
	u.SRPVerifierEnc = verEnc
	return nil
}

func (s *Service) srpSaltVerifier(u *Utilisateur) (salt, verifier *big.Int, err error) {
	if u.SRPSaltEnc == "" || u.SRPVerifierEnc == "" {
		return nil, nil, ErrNotAuthorized("Incorrect username or password.")
	}
	saltHex, err := s.Chiffreur.Dechiffrer(u.SRPSaltEnc)
	if err != nil {
		return nil, nil, err
	}
	verHex, err := s.Chiffreur.Dechiffrer(u.SRPVerifierEnc)
	if err != nil {
		return nil, nil, err
	}
	saltBrut, err := hex.DecodeString(saltHex)
	if err != nil {
		return nil, nil, err
	}
	salt = new(big.Int).SetBytes(saltBrut)
	verifier, ok := new(big.Int).SetString(verHex, 16)
	if !ok {
		return nil, nil, ErrNotAuthorized("Incorrect username or password.")
	}
	return salt, verifier, nil
}

// demarrerSRP crée le challenge PASSWORD_VERIFIER pour A (hex) du client.
func (s *Service) demarrerSRP(u *Utilisateur, client *Client, pool *Pool, aHex string) (*ResultatAuth, error) {
	a, ok := new(big.Int).SetString(strings.TrimSpace(aHex), 16)
	if !ok || a.Sign() <= 0 || new(big.Int).Mod(a, srpN).Sign() == 0 {
		return nil, ErrInvalidParam("Invalid SRP_A value")
	}
	salt, verifier, err := s.srpSaltVerifier(u)
	if err != nil {
		return nil, err
	}
	bBrut := make([]byte, 128)
	if err := s.Alea.Remplir(bBrut); err != nil {
		return nil, err
	}
	b := new(big.Int).Mod(new(big.Int).SetBytes(bBrut), srpN)
	// B = (k*v + g^b) mod N
	grandB := new(big.Int).Mod(new(big.Int).Add(
		new(big.Int).Mul(srpK, verifier),
		new(big.Int).Exp(srpG, b, srpN)), srpN)
	bloc := make([]byte, 64)
	if err := s.Alea.Remplir(bloc); err != nil {
		return nil, err
	}
	bEnc, err := s.Chiffreur.Chiffrer(s.Alea, b.Text(16))
	if err != nil {
		return nil, err
	}
	session, err := s.creerSessionSRP(u, client, a.Text(16), bEnc, base64.StdEncoding.EncodeToString(bloc))
	if err != nil {
		return nil, err
	}
	return &ResultatAuth{
		Challenge: "PASSWORD_VERIFIER",
		Session:   session,
		Parametres: map[string]string{
			"USER_ID_FOR_SRP": u.Username,
			"USERNAME":        u.Username,
			"SRP_B":           grandB.Text(16),
			"SALT":            salt.Text(16),
			"SECRET_BLOCK":    base64.StdEncoding.EncodeToString(bloc),
		},
	}, nil
}

func (s *Service) creerSessionSRP(u *Utilisateur, client *Client, aHex, bEnc, bloc string) (string, error) {
	s.appliquerDefauts()
	brut, err := s.jetonOpaque()
	if err != nil {
		return "", err
	}
	maintenant := s.Horloge.Maintenant()
	err = s.Stockage.PutSession(&SessionChallenge{
		Hash: HashSHA256(brut), PoolID: u.PoolID, Sub: u.Sub, ClientID: client.ID,
		Challenge: "PASSWORD_VERIFIER", ExpiresAt: maintenant.Add(s.SessionTTL), CreatedAt: maintenant,
		SRPA: aHex, SRPBPriveEnc: bEnc, SRPSecretBlock: bloc,
	})
	return brut, err
}

// verifierPreuveSRP contrôle PASSWORD_CLAIM_SIGNATURE du client.
func (s *Service) verifierPreuveSRP(sess *SessionChallenge, u *Utilisateur, reponses map[string]string) error {
	_, verifier, err := s.srpSaltVerifier(u)
	if err != nil {
		return err
	}
	return s.verifierPreuveSRPCoeur(sess, verifier, srpPoolSuffix(u.PoolID)+u.Username,
		reponses["PASSWORD_CLAIM_SECRET_BLOCK"], reponses["PASSWORD_CLAIM_SIGNATURE"], reponses["TIMESTAMP"])
}

func (s *Service) verifierPreuveSRPCoeur(sess *SessionChallenge, verifier *big.Int, identite, blocFourni, signature, timestamp string) error {
	if blocFourni != sess.SRPSecretBlock {
		return ErrNotAuthorized("Incorrect username or password.")
	}
	a, okA := new(big.Int).SetString(sess.SRPA, 16)
	bHex, err := s.Chiffreur.Dechiffrer(sess.SRPBPriveEnc)
	if err != nil {
		return err
	}
	b, okB := new(big.Int).SetString(bHex, 16)
	if !okA || !okB {
		return ErrNotAuthorized("Incorrect username or password.")
	}
	grandB := new(big.Int).Mod(new(big.Int).Add(
		new(big.Int).Mul(srpK, verifier),
		new(big.Int).Exp(srpG, b, srpN)), srpN)
	uScrambling := srpHashInt(srpPad(a), srpPad(grandB))
	if uScrambling.Sign() == 0 {
		return ErrNotAuthorized("Incorrect username or password.")
	}
	// S = (A * v^u)^b mod N
	base := new(big.Int).Mod(new(big.Int).Mul(a, new(big.Int).Exp(verifier, uScrambling, srpN)), srpN)
	secret := new(big.Int).Exp(base, b, srpN)
	derive := hkdf.New(sha256.New, srpPad(secret), srpPad(uScrambling), []byte("Caldera Derived Key"))
	cle := make([]byte, 16)
	if _, err := io.ReadFull(derive, cle); err != nil {
		return err
	}
	bloc, err := base64.StdEncoding.DecodeString(sess.SRPSecretBlock)
	if err != nil {
		return err
	}
	if timestamp == "" {
		return ErrInvalidParam("TIMESTAMP is required")
	}
	mac := hmac.New(sha256.New, cle)
	mac.Write([]byte(identite))
	mac.Write(bloc)
	mac.Write([]byte(timestamp))
	attendue := mac.Sum(nil)
	fournie, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || !hmac.Equal(attendue, fournie) {
		return ErrNotAuthorized("Incorrect username or password.")
	}
	return nil
}

// FormatTimestampSRP : format des SDK ("Tue Jan 1 00:00:00 UTC 2026").
func FormatTimestampSRP(t time.Time) string {
	return t.UTC().Format("Mon Jan 2 15:04:05 UTC 2006")
}

// --- SRP d'appareil (DEVICE_SRP_AUTH / DEVICE_PASSWORD_VERIFIER) ---
// Même protocole, identité = deviceGroupKey + deviceKey (SDK AWS).

func (s *Service) demarrerSRPAppareil(u *Utilisateur, client *Client, appareil *Appareil) (*ResultatAuth, error) {
	saltTexte, err := s.Chiffreur.Dechiffrer(appareil.SaltEnc)
	if err != nil {
		return nil, err
	}
	verTexte, err := s.Chiffreur.Dechiffrer(appareil.VerifierEnc)
	if err != nil {
		return nil, err
	}
	salt, ok1 := decoderGrandNombre(saltTexte)
	verifier, ok2 := decoderGrandNombre(verTexte)
	if !ok1 || !ok2 {
		return nil, ErrInvalidParam("Invalid device verifier")
	}
	bBrut := make([]byte, 128)
	if err := s.Alea.Remplir(bBrut); err != nil {
		return nil, err
	}
	b := new(big.Int).Mod(new(big.Int).SetBytes(bBrut), srpN)
	grandB := new(big.Int).Mod(new(big.Int).Add(
		new(big.Int).Mul(srpK, verifier),
		new(big.Int).Exp(srpG, b, srpN)), srpN)
	bloc := make([]byte, 64)
	if err := s.Alea.Remplir(bloc); err != nil {
		return nil, err
	}
	bEnc, err := s.Chiffreur.Chiffrer(s.Alea, b.Text(16))
	if err != nil {
		return nil, err
	}
	s.appliquerDefauts()
	brut, err := s.jetonOpaque()
	if err != nil {
		return nil, err
	}
	maintenant := s.Horloge.Maintenant()
	// SRPA est rempli par la réponse DEVICE_SRP_AUTH (A du client).
	if err := s.Stockage.PutSession(&SessionChallenge{
		Hash: HashSHA256(brut), PoolID: u.PoolID, Sub: u.Sub, ClientID: client.ID,
		Challenge: "DEVICE_SRP_AUTH", ExpiresAt: maintenant.Add(s.SessionTTL),
		CreatedAt: maintenant, SRPBPriveEnc: bEnc,
		SRPSecretBlock: base64.StdEncoding.EncodeToString(bloc),
		DeviceKey:      appareil.DeviceKey,
	}); err != nil {
		return nil, err
	}
	return &ResultatAuth{
		Challenge: "DEVICE_SRP_AUTH", Session: brut,
		Parametres: map[string]string{
			"SRP_B": grandB.Text(16), "SALT": salt.Text(16),
			"SECRET_BLOCK": base64.StdEncoding.EncodeToString(bloc),
			"USERNAME":     u.Username, "DEVICE_KEY": appareil.DeviceKey,
		},
	}, nil
}

// repondreSRPAppareil : DEVICE_SRP_AUTH (SRP_A) -> DEVICE_PASSWORD_VERIFIER.
func (s *Service) repondreSRPAppareil(sess *SessionChallenge, u *Utilisateur, client *Client, reponses map[string]string) (*ResultatAuth, error) {
	a, ok := new(big.Int).SetString(strings.TrimSpace(reponses["SRP_A"]), 16)
	if !ok || a.Sign() <= 0 || new(big.Int).Mod(a, srpN).Sign() == 0 {
		return nil, ErrInvalidParam("Invalid SRP_A value")
	}
	sess.SRPA = a.Text(16)
	sess.Challenge = "DEVICE_PASSWORD_VERIFIER"
	if err := s.Stockage.PutSession(sess); err != nil {
		return nil, err
	}
	// Nouvelle session opaque pour l'étape suivante.
	brut, err := s.jetonOpaque()
	if err != nil {
		return nil, err
	}
	_ = s.Stockage.DeleteSession(sess.Hash)
	sess.Hash = HashSHA256(brut)
	if err := s.Stockage.PutSession(sess); err != nil {
		return nil, err
	}
	return &ResultatAuth{Challenge: "DEVICE_PASSWORD_VERIFIER", Session: brut,
		Parametres: map[string]string{"USERNAME": u.Username, "DEVICE_KEY": sess.DeviceKey}}, nil
}

func (s *Service) verifierPreuveSRPAppareil(sess *SessionChallenge, u *Utilisateur, reponses map[string]string) error {
	appareil, err := s.appareil(u.Sub, sess.DeviceKey)
	if err != nil || appareil == nil {
		return ErrNotAuthorized("Incorrect username or password.")
	}
	verTexte, err := s.Chiffreur.Dechiffrer(appareil.VerifierEnc)
	if err != nil {
		return err
	}
	verifier, ok := decoderGrandNombre(verTexte)
	if !ok {
		return ErrNotAuthorized("Incorrect username or password.")
	}
	return s.verifierPreuveSRPCoeur(sess, verifier, appareil.DeviceGroupKey+appareil.DeviceKey,
		reponses["DEVICE_PASSWORD_CLAIM_SECRET_BLOCK"],
		reponses["DEVICE_PASSWORD_CLAIM_SIGNATURE"], reponses["TIMESTAMP"])
}
