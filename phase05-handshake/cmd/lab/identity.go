package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"math/big"
	"time"
)

func issue() identity {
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
	return identity{server, cert.Raw, pool}
}
