package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"
)

// loopbackAddress validates the host in a host:port address. It accepts
// localhost, 127.0.0.1, and ::1, and normalizes localhost to 127.0.0.1.
// The caller passes the returned address to the listener to validate the port.
func loopbackAddress(address string) (string, bool) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return "", false
	}
	switch host {
	case "localhost", "127.0.0.1":
		return net.JoinHostPort("127.0.0.1", port), true
	case "::1":
		return net.JoinHostPort(host, port), true
	default:
		return "", false
	}
}

// localCertificate loads or creates the server certificate and writes the
// public development CA to dir/ca.pem. Clients use ca.pem to verify the server.
// The certificate chain and private key persist in dir/server.pem.
func localCertificate(dir string) (tls.Certificate, error) {
	bundle, err := loadOrCreateBundle(dir)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert, err := tls.X509KeyPair(bundle, bundle)
	if err != nil {
		return tls.Certificate{}, err
	}
	if len(cert.Certificate) != 2 {
		return tls.Certificate{}, errors.New("development bundle must contain a leaf and CA")
	}
	// The bundle holds the leaf first, followed by the development CA.
	publicCA := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[1]})
	if err := os.WriteFile(filepath.Join(dir, "ca.pem"), publicCA, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	return cert, nil
}

// loadOrCreateBundle reads dir/server.pem, generating it only if missing.
// Concurrent initializers converge on the first published complete bundle.
func loadOrCreateBundle(dir string) ([]byte, error) {
	bundlePath := filepath.Join(dir, "server.pem")
	bundle, err := os.ReadFile(bundlePath)
	if !os.IsNotExist(err) {
		return bundle, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	bundle, err = generateBundle()
	if err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(dir, "tls-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(bundle)
	closeErr := tmp.Close()
	if writeErr != nil {
		return nil, writeErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	// Publish a complete bundle before any other startup can read it.
	if err := os.Link(tmp.Name(), bundlePath); err != nil && !os.IsExist(err) {
		return nil, err
	}
	return os.ReadFile(bundlePath)
}

// generateBundle creates a development CA and a leaf certificate valid for
// localhost, 127.0.0.1, and ::1. It returns PEM bytes in leaf, CA, and leaf
// private key order.
func generateBundle() ([]byte, error) {
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ca := &x509.Certificate{
		Subject:   pkix.Name{CommonName: "Team Notes development CA"},
		NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(10, 0, 0),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		return nil, err
	}
	serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	leaf := &x509.Certificate{
		NotBefore: ca.NotBefore, NotAfter: ca.NotAfter,
		DNSNames:    []string{"localhost"},
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
		KeyUsage:    x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	issuer, err := x509.ParseCertificate(caDER)
	if err != nil {
		return nil, err
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, issuer, &serverKey.PublicKey, caKey)
	if err != nil {
		return nil, err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(serverKey)
	if err != nil {
		return nil, err
	}
	bundle := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	bundle = append(bundle, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})...)
	return append(bundle, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})...), nil
}
