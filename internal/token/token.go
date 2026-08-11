package token

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Token is the stay-alive credential minted daily by the signer, one per machine.
type Token struct {
	Machine string
	Issued  time.Time
	Expires time.Time
	Nonce   string
	Epoch   uint64
	Wipe    bool
}

// Marshal produces the canonical JSON used for signing. Key order is fixed and
// times are RFC3339 UTC. We build it by hand because map/struct JSON ordering
// is not guaranteed and the signature is byte-exact over this output.
func Marshal(t Token) ([]byte, error) {
	if strings.ContainsAny(t.Machine, `"\`) || strings.ContainsAny(t.Nonce, `"\`) {
		return nil, errors.New("token: machine/nonce must not contain quotes or backslashes")
	}
	s := fmt.Sprintf(
		`{"machine":%q,"issued":%q,"expires":%q,"nonce":%q,"epoch":%d,"wipe":%t}`,
		t.Machine,
		t.Issued.UTC().Format(time.RFC3339),
		t.Expires.UTC().Format(time.RFC3339),
		t.Nonce,
		t.Epoch,
		t.Wipe,
	)
	return []byte(s), nil
}

// Unmarshal parses canonical token JSON. It is intentionally strict.
func Unmarshal(b []byte) (Token, error) {
	var raw struct {
		Machine string `json:"machine"`
		Issued  string `json:"issued"`
		Expires string `json:"expires"`
		Nonce   string `json:"nonce"`
		Epoch   uint64 `json:"epoch"`
		Wipe    bool   `json:"wipe"`
	}
	if err := strictJSON(b, &raw); err != nil {
		return Token{}, err
	}
	iss, err := time.Parse(time.RFC3339, raw.Issued)
	if err != nil {
		return Token{}, fmt.Errorf("token: bad issued: %w", err)
	}
	exp, err := time.Parse(time.RFC3339, raw.Expires)
	if err != nil {
		return Token{}, fmt.Errorf("token: bad expires: %w", err)
	}
	return Token{
		Machine: raw.Machine,
		Issued:  iss.UTC(),
		Expires: exp.UTC(),
		Nonce:   raw.Nonce,
		Epoch:   raw.Epoch,
		Wipe:    raw.Wipe,
	}, nil
}

// strictJSON keeps the token package free of surprises; defined here so the
// package has no external deps. It rejects unknown fields.
func strictJSON(b []byte, v any) error {
	dec := jsonDecoder(b)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("token: %w", err)
	}
	return nil
}

// helper kept separate so imports stay obvious
func jsonDecoder(b []byte) *json.Decoder { return json.NewDecoder(bytes.NewReader(b)) }
