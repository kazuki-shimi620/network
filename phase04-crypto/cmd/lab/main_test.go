package main

import (
	"crypto/rand"
	"testing"
)

func TestIdentity(t *testing.T) { identity() }
func TestExchange(t *testing.T) { exchange() }
func TestNonceSequence(t *testing.T) {
	key := make([]byte, 32)
	must(rand.Read(key))
	s := sender{a: gcm(key)}
	seen := map[string]bool{}
	for i := 0; i < 4096; i++ {
		frame := must(s.seal(nil, nil))
		nonce := string(frame[:12])
		if seen[nonce] {
			t.Fatalf("repeated nonce at %d", i)
		}
		seen[nonce] = true
	}
}
