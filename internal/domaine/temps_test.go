package domaine

import (
	"bytes"
	"testing"
	"time"
)

func TestHorlogeFixeAvance(t *testing.T) {
	depart := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	h := &HorlogeFixe{Instant: depart}
	h.Avancer(5 * time.Minute)
	if got := h.Maintenant(); !got.Equal(depart.Add(5 * time.Minute)) {
		t.Fatalf("Maintenant() = %v, attendu %v", got, depart.Add(5*time.Minute))
	}
}

func TestAleaRempliDepuisLaSource(t *testing.T) {
	a := AleaSysteme{Source: bytes.NewReader([]byte{1, 2, 3, 4})}
	b := make([]byte, 4)
	if err := a.Remplir(b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, []byte{1, 2, 3, 4}) {
		t.Fatalf("Remplir() = %v", b)
	}
}
