package main

import (
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"io"
	"testing"
)

func TestHandshake(t *testing.T) {
	id := issue()
	for _, mode := range []string{"normal", "hostname", "signature", "serverFinished", "clientFinished", "record"} {
		t.Run(mode, func(t *testing.T) {
			sent, c, s := run(id, mode, io.Discard)
			t.Logf("application sent=%v client=%v server=%v", sent, c, s)
			var host x509.HostnameError
			ok := false
			switch mode {
			case "normal":
				ok = sent && c == nil && s == nil
			case "hostname":
				ok = !sent && errors.As(c, &host)
			case "signature":
				ok = !sent && errors.Is(c, rsa.ErrVerification)
			case "serverFinished":
				ok = !sent && errors.Is(c, errFinished)
			case "clientFinished":
				ok = !sent && errors.Is(s, errFinished)
			case "record":
				ok = sent && errors.Is(c, io.EOF) && s != nil && s.Error() == "cipher: message authentication failed"
			}
			if !ok {
				t.Fatal("unexpected outcome")
			}
		})
	}
}
