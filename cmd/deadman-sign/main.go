// cmd/deadman-sign/main.go
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mathias1879/deadman/internal/token"
)

func runKeygen(keyPath, pubPath string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	seed := priv.Seed() // 32 bytes; reconstruct with ed25519.NewKeyFromSeed
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(seed)), 0o600); err != nil {
		return err
	}
	return os.WriteFile(pubPath, []byte(base64.StdEncoding.EncodeToString(pub)), 0o644)
}

func loadPriv(keyPath string) (ed25519.PrivateKey, error) {
	b, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, err
	}
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("bad seed length %d", len(seed))
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func runSign(keyPath string, tok token.Token) ([]byte, error) {
	priv, err := loadPriv(keyPath)
	if err != nil {
		return nil, err
	}
	return token.Sign(tok, priv)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: deadman-sign [keygen|sign|arm|disarm] ...")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "keygen":
		fs := flag.NewFlagSet("keygen", flag.ExitOnError)
		key := fs.String("key", "deadman.key", "private key output path")
		pub := fs.String("pub", "deadman.pub", "public key output path")
		_ = fs.Parse(os.Args[2:])
		if err := runKeygen(*key, *pub); err != nil {
			fmt.Fprintln(os.Stderr, "keygen:", err)
			os.Exit(1)
		}
	case "sign":
		fs := flag.NewFlagSet("sign", flag.ExitOnError)
		key := fs.String("key", "deadman.key", "private key path")
		machine := fs.String("machine", "", "target machine id")
		epoch := fs.Uint64("epoch", 0, "monotonic epoch")
		ttl := fs.Duration("ttl", 24*time.Hour, "token lifetime")
		wipe := fs.Bool("wipe", false, "poison token: fire immediately")
		nonce := fs.String("nonce", fmt.Sprintf("%d", time.Now().UnixNano()), "nonce")
		_ = fs.Parse(os.Args[2:])
		if *machine == "" {
			fmt.Fprintln(os.Stderr, "sign: -machine required")
			os.Exit(2)
		}
		now := time.Now().UTC()
		env, err := runSign(*key, token.Token{
			Machine: *machine,
			Issued:  now,
			Expires: now.Add(*ttl),
			Nonce:   *nonce,
			Epoch:   *epoch,
			Wipe:    *wipe,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "sign:", err)
			os.Exit(1)
		}
		os.Stdout.Write(env)
	case "arm", "disarm":
		fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
		key := fs.String("key", "deadman.key", "private key path")
		machine := fs.String("machine", "", "target machine id")
		epoch := fs.Uint64("epoch", 0, "monotonic epoch")
		_ = fs.Parse(os.Args[2:])
		if *machine == "" {
			fmt.Fprintln(os.Stderr, os.Args[1]+": -machine required")
			os.Exit(2)
		}
		now := time.Now().UTC()
		env, err := runSign(*key, token.Token{
			Machine: *machine,
			Issued:  now,
			Expires: now.Add(30 * time.Minute),
			Nonce:   os.Args[1] + ":" + fmt.Sprintf("%d", now.UnixNano()),
			Epoch:   *epoch,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, os.Args[1]+":", err)
			os.Exit(1)
		}
		os.Stdout.Write(env)
	default:
		fmt.Fprintln(os.Stderr, "unknown subcommand:", os.Args[1])
		os.Exit(2)
	}
}
