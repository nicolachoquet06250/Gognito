package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/nicolachoquet06250/Gognito/internal/config"
	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

// Faux serveur SMTP minimal pour vérifier la livraison Mailpit.
func TestEnvoiSMTPCode(t *testing.T) {
	ecouteur, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ecouteur.Close()
	recu := make(chan string, 1)
	go func() {
		conn, err := ecouteur.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		lecteur := bufio.NewReader(conn)
		conn.Write([]byte("220 faux ESMTP\r\n"))
		var contenu strings.Builder
		enDonnees := false
		for {
			ligne, err := lecteur.ReadString('\n')
			if err != nil {
				break
			}
			if enDonnees {
				contenu.WriteString(ligne)
				if strings.TrimSpace(ligne) == "." {
					conn.Write([]byte("250 OK\r\n"))
					enDonnees = false
				}
				continue
			}
			switch {
			case strings.HasPrefix(ligne, "EHLO"), strings.HasPrefix(ligne, "HELO"):
				conn.Write([]byte("250 faux\r\n"))
			case strings.HasPrefix(ligne, "MAIL"), strings.HasPrefix(ligne, "RCPT"):
				conn.Write([]byte("250 OK\r\n"))
			case strings.HasPrefix(ligne, "DATA"):
				conn.Write([]byte("354 go\r\n"))
				enDonnees = true
			case strings.HasPrefix(ligne, "QUIT"):
				conn.Write([]byte("221 bye\r\n"))
				recu <- contenu.String()
				return
			default:
				conn.Write([]byte("250 OK\r\n"))
			}
		}
		recu <- contenu.String()
	}()
	cfg := &config.Config{SMTPAddr: ecouteur.Addr().String(), SMTPFrom: "gognito@localhost"}
	err = envoyerSMTP(cfg, domaine.LivraisonCode{
		Username: "marie@exemple.fr", Type: "confirmation", Code: "123456",
		Destination: "marie@exemple.fr", ExpiresAt: time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case contenu := <-recu:
		if !strings.Contains(contenu, "123456") {
			t.Fatalf("email sans le code : %q", contenu)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("aucun email reçu")
	}
}
