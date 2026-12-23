package main

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

type identity struct {
	key   *rsa.PrivateKey
	cert  []byte
	roots *x509.CertPool
}

func must[T any](v T, e error) T {
	if e != nil {
		panic(e)
	}
	return v
}
func fresh() *ecdh.PrivateKey { return must(ecdh.X25519().GenerateKey(rand.Reader)) }
func digest(parts ...[]byte) []byte {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}
func derive(local *ecdh.PrivateKey, remote, transcript []byte) ([]byte, error) {
	peer, e := ecdh.X25519().NewPublicKey(remote)
	if e != nil {
		return nil, e
	}
	secret, e := local.ECDH(peer)
	if e != nil {
		return nil, e
	}
	return hkdf.Key(sha256.New, secret, transcript, "lab5/v1", 32)
}
func sub(key []byte, label string) []byte { return must(hkdf.Key(sha256.New, key, nil, label, 32)) }
func finished(k []byte, role string, t []byte) []byte {
	h := hmac.New(sha256.New, sub(k, role+" finished"))
	h.Write(t)
	return h.Sum(nil)
}

// Exactly one record per direction and fresh connection.
func box(k []byte, direction string) cipher.AEAD {
	return must(cipher.NewGCMWithRandomNonce(must(aes.NewCipher(sub(k, direction)))))
}
func send(c net.Conn, p []byte) error { _, e := io.Copy(c, bytes.NewReader(p)); return e }
func read(c net.Conn, n int) ([]byte, error) {
	p := make([]byte, n)
	_, e := io.ReadFull(c, p)
	return p, e
}
func inject(mode, label string, b []byte) {
	if mode == label {
		b[0] ^= 1
	}
}

var errFinished = errors.New("Finished mismatch")

const message = "LAB-001"

func serve(c net.Conn, id identity, mode string) error {
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	ch, e := read(c, 32)
	if e != nil {
		return e
	}
	priv := fresh()
	sh := priv.PublicKey().Bytes()
	t := digest(ch, sh, id.cert)
	k, e := derive(priv, ch, t)
	if e != nil {
		return e
	}
	sig := must(rsa.SignPSS(rand.Reader, id.key, crypto.SHA256, t, nil))
	inject(mode, "signature", sig)
	sf := finished(k, "server", digest(t, sig))
	inject(mode, "serverFinished", sf)
	if e = send(c, bytes.Join([][]byte{sh, id.cert, sig, sf}, nil)); e != nil {
		return e
	}
	cf, e := read(c, 32)
	if e != nil {
		return e
	}
	if !hmac.Equal(cf, finished(k, "client", digest(t, sig, sf))) {
		return errFinished
	}
	// Confirm server acceptance before the client releases its request.
	ack := finished(k, "accepted", digest(t, sig, sf, cf))
	if e = send(c, ack); e != nil {
		return e
	}
	a := box(k, "request")
	frame, e := read(c, len(message)+a.Overhead())
	if e != nil {
		return e
	}
	p, e := a.Open(nil, nil, frame, t)
	if e != nil {
		return e
	}
	return send(c, box(k, "response").Seal(nil, nil, p, t))
}

func client(c net.Conn, roots *x509.CertPool, certSize int, mode string, log io.Writer) (bool, error) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	priv := fresh()
	ch := priv.PublicKey().Bytes()
	if e := send(c, ch); e != nil {
		return false, e
	}
	fmt.Fprintln(log, "1 C -> S ClientHello (X25519)")
	raw, e := read(c, 32+certSize+256+32)
	if e != nil {
		return false, e
	}
	sh, der := raw[:32], raw[32:32+certSize]
	tail := raw[32+certSize:]
	sig, sf := tail[:256], tail[256:]
	t := digest(ch, sh, der)
	k, e := derive(priv, sh, t)
	if e != nil {
		return false, e
	}
	fmt.Fprintln(log, "2 S -> C ServerHello / X25519 + HKDF")
	cert, e := x509.ParseCertificate(der)
	if e != nil {
		return false, e
	}
	name := "server.test"
	if mode == "hostname" {
		name = "other.test"
	}
	if _, e = cert.Verify(x509.VerifyOptions{DNSName: name, Roots: roots}); e != nil {
		return false, e
	}
	pub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return false, errors.New("expected RSA")
	}
	if e = rsa.VerifyPSS(pub, crypto.SHA256, t, sig, nil); e != nil {
		return false, e
	}
	fmt.Fprintln(log, "3 C verified certificate and RSA-PSS transcript signature")
	if !hmac.Equal(sf, finished(k, "server", digest(t, sig))) {
		return false, errFinished
	}
	cf := finished(k, "client", digest(t, sig, sf))
	inject(mode, "clientFinished", cf)
	if e = send(c, cf); e != nil {
		return false, e
	}
	ack, e := read(c, 32)
	if e != nil {
		return false, e
	}
	if !hmac.Equal(ack, finished(k, "accepted", digest(t, sig, sf, cf))) {
		return false, errFinished
	}
	fmt.Fprintln(log, "4 Both Finished verified / server acceptance confirmed")
	frame := box(k, "request").Seal(nil, nil, []byte(message), t)
	inject(mode, "record", frame[12:])
	if e = send(c, frame); e != nil {
		return false, e
	}
	a := box(k, "response")
	reply, e := read(c, len(message)+a.Overhead())
	if e != nil {
		return true, e
	}
	p, e := a.Open(nil, nil, reply, t)
	if e != nil {
		return true, e
	}
	if string(p) != message {
		return true, errors.New("echo mismatch")
	}
	fmt.Fprintln(log, "5 AES-256-GCM echo verified:", string(p))
	return true, nil
}
func run(id identity, mode string, w io.Writer) (bool, error, error) {
	l := must(net.Listen("tcp4", "127.0.0.1:0"))
	defer l.Close()
	done := make(chan error, 1)
	go func() {
		c, e := l.Accept()
		if e == nil {
			e = serve(c, id, mode)
		}
		done <- e
	}()
	c := must(net.DialTimeout("tcp4", l.Addr().String(), 3*time.Second))
	sent, e := client(c, id.roots, len(id.cert), mode, w)
	return sent, e, <-done
}
func main() {
	sent, c, s := run(issue(), "", os.Stdout)
	if !sent || c != nil || s != nil {
		panic(fmt.Sprint(c, s))
	}
}
