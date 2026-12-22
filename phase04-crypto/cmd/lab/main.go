package main

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"time"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func require(ok bool, label string) {
	if !ok {
		panic(label)
	}
	fmt.Println("PASS", label)
}

func identity() {
	caKey := must(rsa.GenerateKey(rand.Reader, 2048))
	server := must(rsa.GenerateKey(rand.Reader, 2048))
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	ca.Subject.CommonName = "Lab CA"
	root := must(x509.ParseCertificate(must(x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey))))
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: []string{"server.test"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	cert := must(x509.ParseCertificate(must(x509.CreateCertificate(rand.Reader, leaf, root, &server.PublicKey, caKey))))
	pool := x509.NewCertPool()
	pool.AddCert(root)
	verify := func(name string, t time.Time, roots *x509.CertPool) error {
		_, err := cert.Verify(x509.VerifyOptions{Roots: roots, DNSName: name, CurrentTime: t})
		return err
	}
	require(verify("server.test", now, pool) == nil, "trusted server.test")
	var host x509.HostnameError
	require(errors.As(verify("other.test", now, pool), &host), "reject wrong hostname")
	var unknown x509.UnknownAuthorityError
	require(errors.As(verify("server.test", now, x509.NewCertPool()), &unknown), "reject unknown CA")
	var invalid x509.CertificateInvalidError
	require(errors.As(verify("server.test", now.Add(2*time.Hour), pool), &invalid) && invalid.Reason == x509.Expired, "reject expired certificate")
	hash := sha256.Sum256([]byte("signed message"))
	sig := must(rsa.SignPSS(rand.Reader, server, crypto.SHA256, hash[:], nil))
	pub := cert.PublicKey.(*rsa.PublicKey)
	require(rsa.VerifyPSS(pub, crypto.SHA256, hash[:], sig, nil) == nil, "RSA-PSS SHA-256")
	changed := sha256.Sum256([]byte("changed message"))
	require(errors.Is(rsa.VerifyPSS(pub, crypto.SHA256, changed[:], sig, nil), rsa.ErrVerification), "reject changed message")
}

func derive(local *ecdh.PrivateKey, peer *ecdh.PublicKey, salt []byte, info string) []byte {
	shared := must(local.ECDH(peer))
	return must(hkdf.Key(sha256.New, shared, salt, info, 32))
}

// One sender per fresh directional key. Never resume a key with a reset counter.
type sender struct {
	a    cipher.AEAD
	next uint64
}

func (s *sender) seal(msg, aad []byte) ([]byte, error) {
	if s.next == ^uint64(0) {
		return nil, errors.New("rotate key")
	}
	nonce := make([]byte, 12)
	binary.BigEndian.PutUint64(nonce[4:], s.next)
	s.next++
	return s.a.Seal(nonce, nonce, msg, aad), nil
}
func gcm(key []byte) cipher.AEAD { return must(cipher.NewGCM(must(aes.NewCipher(key)))) }
func exchange() {
	curve := ecdh.X25519()
	client := must(curve.GenerateKey(rand.Reader))
	server := must(curve.GenerateKey(rand.Reader))
	salt := make([]byte, 32)
	must(rand.Read(salt))
	ck := derive(client, server.PublicKey(), salt, "lab/c2s")
	sk := derive(server, client.PublicKey(), salt, "lab/c2s")
	require(bytes.Equal(ck, sk), "X25519 + HKDF-SHA256 matching keys")
	require(!bytes.Equal(ck, derive(client, server.PublicKey(), salt, "lab/s2c")), "distinct directional keys")
	s := sender{a: gcm(ck)}
	receiver := gcm(sk)
	msg, aad := []byte("hello"), []byte("lab/v1")
	open := func(frame, header []byte) ([]byte, error) { return receiver.Open(nil, frame[:12], frame[12:], header) }
	frame := must(s.seal(msg, aad))
	second := must(s.seal(msg, aad))
	require(!bytes.Equal(frame[:12], second[:12]), "distinct nonces")
	require(bytes.Equal(must(open(frame, aad)), msg) && bytes.Equal(must(open(second, aad)), msg), "AES-256-GCM round trips")
	for _, tc := range []struct {
		name  string
		index int
	}{{"nonce", 0}, {"ciphertext", 12}, {"tag", len(frame) - 1}} {
		bad := bytes.Clone(frame)
		bad[tc.index] ^= 1
		_, err := open(bad, aad)
		require(err != nil, "reject changed "+tc.name)
	}
	_, err := open(frame, []byte("lab/v2"))
	require(err != nil, "reject changed AAD")
	s.next = ^uint64(0)
	_, err = s.seal(msg, aad)
	require(err != nil, "stop before counter wrap")
}
func main() { identity(); exchange() }
