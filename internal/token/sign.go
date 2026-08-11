package token

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

type envelope struct {
	Token string `json:"token"`
	Sig   string `json:"sig"`
}

// Sign marshals the token canonically and wraps it with an Ed25519 signature.
func Sign(t Token, priv ed25519.PrivateKey) ([]byte, error) {
	canonical, err := Marshal(t)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, canonical)
	env := envelope{
		Token: string(canonical),
		Sig:   base64.StdEncoding.EncodeToString(sig),
	}
	return json.Marshal(env)
}

// Verify checks the envelope signature against pub and returns the token.
func Verify(b []byte, pub ed25519.PublicKey) (Token, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var env envelope
	if err := dec.Decode(&env); err != nil {
		return Token{}, fmt.Errorf("verify: bad envelope: %w", err)
	}
	sig, err := base64.StdEncoding.DecodeString(env.Sig)
	if err != nil {
		return Token{}, fmt.Errorf("verify: bad sig encoding: %w", err)
	}
	if !ed25519.Verify(pub, []byte(env.Token), sig) {
		return Token{}, errors.New("verify: signature does not match")
	}
	return Unmarshal([]byte(env.Token))
}
