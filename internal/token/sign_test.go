package token

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func keypair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestSignThenVerifyRoundTrips(t *testing.T) {
	pub, priv := keypair(t)
	env, err := Sign(sampleToken(), priv)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(env, pub)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got != sampleToken() {
		t.Fatalf("verified token mismatch: %+v", got)
	}
}

func TestVerifyRejectsWrongKey(t *testing.T) {
	_, priv := keypair(t)
	otherPub, _ := keypair(t)
	env, _ := Sign(sampleToken(), priv)
	if _, err := Verify(env, otherPub); err == nil {
		t.Fatal("expected verification failure with wrong key")
	}
}

func TestVerifyRejectsTamperedPayload(t *testing.T) {
	pub, priv := keypair(t)
	env, _ := Sign(sampleToken(), priv)
	// flip a byte inside the envelope
	env[len(env)/2] ^= 0xFF
	if _, err := Verify(env, pub); err == nil {
		t.Fatal("expected verification failure on tampered envelope")
	}
}
