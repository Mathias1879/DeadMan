package token

import (
	"testing"
	"time"
)

func sampleToken() Token {
	return Token{
		Machine: "arcadia",
		Issued:  time.Date(2026, 8, 10, 22, 15, 0, 0, time.UTC),
		Expires: time.Date(2026, 8, 11, 22, 15, 0, 0, time.UTC),
		Nonce:   "9f3c",
		Epoch:   47,
		Wipe:    false,
	}
}

func TestMarshalIsCanonicalAndStable(t *testing.T) {
	want := `{"machine":"arcadia","issued":"2026-08-10T22:15:00Z","expires":"2026-08-11T22:15:00Z","nonce":"9f3c","epoch":47,"wipe":false}`
	got, err := Marshal(sampleToken())
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(got) != want {
		t.Fatalf("canonical mismatch:\n got=%s\nwant=%s", got, want)
	}
}

func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	b, err := Marshal(sampleToken())
	if err != nil {
		t.Fatal(err)
	}
	got, err := Unmarshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if got != sampleToken() {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}

func TestMarshalUnmarshalRoundTripControlBytes(t *testing.T) {
	// Token with control bytes in machine and nonce must survive round-trip
	tok := Token{
		Machine: "test\x07device",
		Issued:  time.Date(2026, 8, 10, 22, 15, 0, 0, time.UTC),
		Expires: time.Date(2026, 8, 11, 22, 15, 0, 0, time.UTC),
		Nonce:   "abc\x0bdef",
		Epoch:   42,
		Wipe:    true,
	}
	b, err := Marshal(tok)
	if err != nil {
		t.Fatalf("Marshal with control bytes: %v", err)
	}
	got, err := Unmarshal(b)
	if err != nil {
		t.Fatalf("Unmarshal with control bytes: %v", err)
	}
	if got != tok {
		t.Fatalf("round trip mismatch with control bytes: got %+v, want %+v", got, tok)
	}
}

func TestUnmarshalRejectsTrailingData(t *testing.T) {
	b := []byte(`{"machine":"test","issued":"2026-08-10T22:15:00Z","expires":"2026-08-11T22:15:00Z","nonce":"9f3c","epoch":47,"wipe":false}JUNK`)
	_, err := Unmarshal(b)
	if err == nil {
		t.Fatal("Unmarshal should reject trailing data, but did not")
	}
	if err.Error() != "token: trailing data after JSON" {
		t.Fatalf("expected 'trailing data after JSON' error, got: %v", err)
	}
}
