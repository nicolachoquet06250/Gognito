// Package domaine contient la logique métier de Gognito, indépendante
// du protocole AWS et du stockage (ADR-0011).
package domaine

import (
	"crypto/rand"
	"io"
	"time"
)

// Horloge abstrait le temps pour tester les expirations (codes, jetons)
// sans attendre en temps réel.
type Horloge interface {
	Maintenant() time.Time
}

// HorlogeSysteme lit l'horloge de la machine, en UTC.
type HorlogeSysteme struct{}

func (HorlogeSysteme) Maintenant() time.Time { return time.Now().UTC() }

// HorlogeFixe rend toujours le même instant ; les tests l'avancent à la main.
type HorlogeFixe struct{ Instant time.Time }

func (h *HorlogeFixe) Maintenant() time.Time   { return h.Instant }
func (h *HorlogeFixe) Avancer(d time.Duration) { h.Instant = h.Instant.Add(d) }

// Alea abstrait la source d'aléa (codes, secrets, identifiants).
type Alea interface {
	Remplir(b []byte) error
}

// AleaSysteme utilise crypto/rand.
type AleaSysteme struct{ Source io.Reader }

func (a AleaSysteme) Remplir(b []byte) error {
	src := a.Source
	if src == nil {
		src = rand.Reader
	}
	_, err := io.ReadFull(src, b)
	return err
}
