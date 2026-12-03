package arca

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"strings"
	"time"
)

// AliasCertificado es el nombre con el que el usuario da de alta el certificado en ARCA
// ("Administración de Certificados Digitales") y lo elige como representante de los web services.
const AliasCertificado = "facti"

// GenerarPedido arma la clave privada y el pedido de certificado (CSR) para que el usuario lo suba
// en ARCA. ARCA exige el CUIT en el serialNumber ("CUIT 20123456789") y un alias en el CN.
func GenerarPedido(cuit, nombre string) (keyPEM, csrPEM []byte, err error) {
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}
	org := strings.TrimSpace(nombre)
	if org == "" {
		org = cuit
	}
	pedido := &x509.CertificateRequest{
		Subject: pkix.Name{
			Country:      []string{"AR"},
			Organization: []string{org},
			CommonName:   AliasCertificado,
			SerialNumber: "CUIT " + cuit,
		},
		SignatureAlgorithm: x509.SHA256WithRSA,
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, pedido, clave)
	if err != nil {
		return nil, nil, err
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(clave)})
	csrPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der})
	return keyPEM, csrPEM, nil
}

// Errores al validar el certificado que sube el usuario (se muestran tal cual).
var (
	ErrCertificadoIlegible  = errors.New("El archivo no es un certificado. Subí el que descargaste de ARCA (termina en .crt o .pem).")
	ErrCertificadoOtraClave = errors.New("Ese certificado no es el del pedido que bajaste de Facti. Volvé a subir en ARCA el pedido de Facti y descargá el certificado nuevo.")
	ErrCertificadoOtroCuit  = errors.New("Ese certificado es de otro CUIT.")
	ErrCertificadoVencido   = errors.New("Ese certificado está vencido. Generá uno nuevo en ARCA con el pedido de Facti.")
)

// ValidarCertificado comprueba que el certificado de ARCA corresponda a la clave del pedido y al CUIT,
// y que esté vigente. Devuelve el certificado en PEM (normalizado) y su vencimiento.
func ValidarCertificado(certificado, keyPEM []byte, cuit string, ahora time.Time) ([]byte, time.Time, error) {
	cert, err := leerCertificado(certificado)
	if err != nil {
		// ARCA a veces lo da en DER.
		if c, errDER := x509.ParseCertificate(certificado); errDER == nil {
			cert, err = c, nil
		} else {
			return nil, time.Time{}, ErrCertificadoIlegible
		}
	}
	clave, err := leerClave(keyPEM)
	if err != nil {
		return nil, time.Time{}, err
	}
	priv, ok := clave.(*rsa.PrivateKey)
	pub, ok2 := cert.PublicKey.(*rsa.PublicKey)
	if !ok || !ok2 || !priv.PublicKey.Equal(pub) {
		return nil, time.Time{}, ErrCertificadoOtraClave
	}
	if sn := strings.TrimSpace(cert.Subject.SerialNumber); sn != "" && strings.ReplaceAll(sn, " ", "") != "CUIT"+cuit {
		return nil, time.Time{}, ErrCertificadoOtroCuit
	}
	if ahora.After(cert.NotAfter) {
		return nil, time.Time{}, ErrCertificadoVencido
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}), cert.NotAfter, nil
}
