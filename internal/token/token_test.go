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
