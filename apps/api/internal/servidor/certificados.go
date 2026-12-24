package servidor

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"facti/api/internal/arca"
	"facti/api/internal/datos"
)

// Cada usuario factura con su propio certificado de ARCA: Facti arma la clave y el pedido (CSR),
// el usuario lo da de alta en ARCA y sube el certificado que le devuelve. Así Facti no es
// representante de nadie y el usuario nunca comparte su clave fiscal.

// claveCertificados es la clave AES-256 para cifrar las claves privadas de los usuarios:
// FACTI_CLAVE_CERTIFICADOS (base64 de 32 bytes) o, si no está, una derivada de la clave de Facti.
// Una vez que hay certificados guardados no se puede cambiar (no se podrían leer).
func claveCertificados(env string, keyFacti []byte) ([]byte, error) {
	if env != "" {
		k, err := base64.StdEncoding.DecodeString(env)
		if err != nil || len(k) != 32 {
			return nil, &ConfiguracionError{Mensaje: "FACTI_CLAVE_CERTIFICADOS tiene que ser 32 bytes en base64"}
		}
		return k, nil
	}
	return hkdf.Key(sha256.New, keyFacti, nil, "facti-certificados-usuarios", 32)
}

func cifrar(clave, texto []byte) ([]byte, error) {
	gcm, err := gcmDe(clave)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, texto, nil), nil
}

func descifrar(clave, cifrado []byte) ([]byte, error) {
	gcm, err := gcmDe(clave)
	if err != nil {
		return nil, err
	}
	n := gcm.NonceSize()
	if len(cifrado) < n {
		return nil, errors.New("clave cifrada inválida")
	}
	return gcm.Open(nil, cifrado[:n], cifrado[n:], nil)
}

func gcmDe(clave []byte) (cipher.AEAD, error) {
	if len(clave) != 32 {
		return nil, &ConfiguracionError{Mensaje: "Falta la clave para cifrar los certificados"}
	}
	b, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

var errFaltaCertificado = &errorPedido{
	estado: http.StatusConflict, codigo: "falta_certificado",
	mensaje: "Para facturar falta conectar Facti con ARCA: subí tu certificado en el paso \"Conectar con ARCA\".",
}

// WsfeDeCuenta devuelve el cliente de WSFEv1 con el que factura la cuenta: con su propio certificado,
// o con el de Facti si es el mismo CUIT (o si está activa la delegación).
func (c *ClientesArca) WsfeDeCuenta(ctx context.Context, d datos.Datos, cuenta datos.Cuenta) (*arca.Wsfe, error) {
	cert, err := d.Certificado(ctx, cuenta.ID)
	if err != nil {
		return nil, err
	}
	if cert != nil && cert.Certificado != "" && cert.Cuit == cuenta.Cuit {
		return c.propio(cuenta.Cuit, cert)
	}
	if c.sinCertificadoPropio(cuenta.Cuit) {
		return c.WsfeDe(cuenta.Cuit), nil
	}
	return nil, errFaltaCertificado
}

// sinCertificadoPropio: el CUIT puede facturar con el certificado de Facti (es el suyo, o hay delegación).
func (c *ClientesArca) sinCertificadoPropio(cuit string) bool {
	return cuit != "" && (cuit == c.Cfg.CuitCertificado || c.Delegacion)
}

func (c *ClientesArca) propio(cuit string, cert *datos.Certificado) (*arca.Wsfe, error) {
	cl, err := c.clientePropio(cuit, cert)
	if err != nil {
		return nil, err
	}
	return cl.wsfe, nil
}

// clientePropio arma (una sola vez por certificado) los clientes de WSFEv1 y WSFEX con el certificado
// de la cuenta. Comparten la caché de tickets (uno por servicio).
func (c *ClientesArca) clientePropio(cuit string, cert *datos.Certificado) (*clientesCuenta, error) {
	suma := sha256.Sum256([]byte(cert.Certificado))
	id := cuit + "-" + hex.EncodeToString(suma[:8])
	c.mu.Lock()
	defer c.mu.Unlock()
	if cl, ok := c.propios[id]; ok {
		return cl, nil
	}
	key, err := descifrar(c.ClaveCertificados, cert.ClaveCifrada)
	if err != nil {
		return nil, errors.New("no se pudo leer el certificado guardado de la cuenta")
	}
	cfg := c.Cfg
	cfg.CuitCertificado = cuit
	cfg.CertPEM = []byte(cert.Certificado)
	cfg.KeyPEM = key
	tickets := arca.NuevaCacheTickets(cfg)
	cl := &clientesCuenta{wsfe: arca.NuevoWsfe(cfg, tickets, cuit), wsfex: arca.NuevoWsfex(cfg, tickets, cuit)}
	if c.propios == nil {
		c.propios = map[string]*clientesCuenta{}
	}
	c.propios[id] = cl
	return cl, nil
}

// WsfexDeCuenta devuelve el cliente de WSFEX (Factura E) de la cuenta, con las mismas reglas que WsfeDeCuenta.
func (c *ClientesArca) WsfexDeCuenta(ctx context.Context, d datos.Datos, cuenta datos.Cuenta) (*arca.Wsfex, error) {
	cert, err := d.Certificado(ctx, cuenta.ID)
	if err != nil {
		return nil, err
	}
	if cert != nil && cert.Certificado != "" && cert.Cuit == cuenta.Cuit {
		cl, err := c.clientePropio(cuenta.Cuit, cert)
		if err != nil {
			return nil, err
		}
		return cl.wsfex, nil
	}
	if c.sinCertificadoPropio(cuenta.Cuit) {
		return c.WsfexDe(cuenta.Cuit), nil
	}
	return nil, errFaltaCertificado
}

// estadoCertificado es lo que ve la web del certificado de la cuenta.
func estadoCertificado(cert *datos.Certificado, ahora time.Time) map[string]any {
	out := map[string]any{"alias": arca.AliasCertificado, "estado": "sin_pedido"}
	switch {
	case cert == nil:
	case cert.Certificado == "":
		out["estado"] = "pedido"
	case ahora.After(cert.Vence):
		out["estado"] = "vencido"
	default:
		out["estado"] = "listo"
		out["vence"] = cert.Vence.Format("2006-01-02")
	}
	return out
}

// GET /cuenta/certificado
func (s *Servidor) verCertificado(w http.ResponseWriter, r *http.Request) error {
	d, c, err := s.cuenta(r)
	if err != nil {
		return err
	}
	cert, err := d.Certificado(r.Context(), c.ID)
	if err != nil {
		return err
	}
	out := estadoCertificado(cert, s.ahora())
	// El dueño del certificado de Facti (o con delegación) ya puede facturar sin uno propio.
	if out["estado"] != "listo" {
		if cl, err := s.arca(); err == nil && cl.sinCertificadoPropio(c.Cuit) {
			out["estado"] = "listo"
		}
	}
	responderJSON(w, http.StatusOK, out)
	return nil
}

// POST /cuenta/certificado/pedido: arma la clave y el pedido (CSR) para subir en ARCA. Si ya hay un
// pedido sin certificado, devuelve el mismo (así no importa si lo baja dos veces).
func (s *Servidor) pedirCertificado(w http.ResponseWriter, r *http.Request) error {
	d, c, cl, err := s.emisor(r)
	if err != nil {
		return err
	}
	cert, err := d.Certificado(r.Context(), c.ID)
	if err != nil {
		return err
	}
	if cert == nil || cert.Cuit != c.Cuit || cert.Certificado != "" {
		key, csr, err := arca.GenerarPedido(c.Cuit, c.Nombre)
		if err != nil {
			return err
		}
		cifrada, err := cifrar(cl.ClaveCertificados, key)
		if err != nil {
			return err
		}
		nuevo := datos.Certificado{Cuit: c.Cuit, ClaveCifrada: cifrada, Pedido: string(csr)}
		if err := d.GuardarCertificado(r.Context(), c.ID, nuevo); err != nil {
			return err
		}
		cert = &nuevo
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"pedido":  cert.Pedido,
		"archivo": "facti-" + c.Cuit + ".csr",
		"alias":   arca.AliasCertificado,
	})
	return nil
}

// PUT /cuenta/certificado {"certificado": "-----BEGIN CERTIFICATE-----..."} (o el archivo en base64).
func (s *Servidor) subirCertificado(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Certificado string `json:"certificado"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil || strings.TrimSpace(body.Certificado) == "" {
		return pedidoInvalido("certificado_invalido", arca.ErrCertificadoIlegible.Error())
	}
	d, c, cl, err := s.emisor(r)
	if err != nil {
		return err
	}
	cert, err := d.Certificado(r.Context(), c.ID)
	if err != nil {
		return err
	}
	if cert == nil || cert.Cuit != c.Cuit {
		return pedidoInvalido("falta_pedido", "Primero descargá el pedido de certificado de Facti y subilo en ARCA.")
	}
	key, err := descifrar(cl.ClaveCertificados, cert.ClaveCifrada)
	if err != nil {
		return errors.New("no se pudo leer la clave guardada del pedido")
	}
	crudo := []byte(strings.TrimSpace(body.Certificado))
	if !strings.HasPrefix(string(crudo), "-----BEGIN") {
		// La web manda los archivos binarios (DER) en base64.
		if b, err := base64.StdEncoding.DecodeString(string(crudo)); err == nil {
			crudo = b
		}
	}
	pemCert, vence, err := arca.ValidarCertificado(crudo, key, c.Cuit, s.ahora())
	if err != nil {
		return pedidoInvalido("certificado_invalido", err.Error())
	}
	cert.Certificado, cert.Vence = string(pemCert), vence
	if err := d.GuardarCertificado(r.Context(), c.ID, *cert); err != nil {
		return err
	}
	// Con el certificado listo, si ARCA tiene un solo punto de venta Web Services, queda elegido.
	s.elegirPuntoVentaSolo(r.Context(), d, c)
	responderJSON(w, http.StatusOK, estadoCertificado(cert, s.ahora()))
	return nil
}
