package token

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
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

// jsonString properly escapes a string for JSON embedding using the standard encoder.
func jsonString(s string) (string, error) {
	b, err := json.Marshal(s) // produces a valid JSON string literal incl. surrounding quotes
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Marshal produces the canonical JSON used for signing. Key order is fixed and
// times are RFC3339 UTC. We build it by hand because map/struct JSON ordering
// is not guaranteed and the signature is byte-exact over this output.
func Marshal(t Token) ([]byte, error) {
	machine, err := jsonString(t.Machine)
	if err != nil {
		return nil, fmt.Errorf("token: invalid machine: %w", err)
	}
	nonce, err := jsonString(t.Nonce)
	if err != nil {
		return nil, fmt.Errorf("token: invalid nonce: %w", err)
	}
	issued, err := jsonString(t.Issued.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("token: invalid issued: %w", err)
	}
	expires, err := jsonString(t.Expires.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("token: invalid expires: %w", err)
	}
	s := fmt.Sprintf(
		`{"machine":%s,"issued":%s,"expires":%s,"nonce":%s,"epoch":%d,"wipe":%t}`,
		machine,
		issued,
		expires,
		nonce,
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
	dec := jsonDecoder(b)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return Token{}, fmt.Errorf("token: %w", err)
	}
	if dec.More() {
		return Token{}, errors.New("token: trailing data after JSON")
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

// helper kept separate so imports stay obvious
func jsonDecoder(b []byte) *json.Decoder { return json.NewDecoder(bytes.NewReader(b)) }
