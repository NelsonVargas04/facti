package servidor

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"facti/api/internal/arca"
	"facti/api/internal/datos"
)

// firmarComoArca hace lo que ARCA en "Administración de Certificados Digitales": firma el pedido.
func firmarComoArca(t *testing.T, csrPEM string) []byte {
	t.Helper()
	b, _ := pem.Decode([]byte(csrPEM))
	if b == nil {
		t.Fatal("el pedido no es PEM")
	}
	csr, err := x509.ParseCertificateRequest(b.Bytes)
	if err != nil || csr.CheckSignature() != nil {
		t.Fatalf("pedido inválido: %v", err)
	}
	caKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Computadores"}, IsCA: true,
		NotBefore: hoy.Add(-time.Hour), NotAfter: hoy.AddDate(5, 0, 0), BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	cert := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: csr.Subject, NotBefore: hoy.Add(-time.Hour), NotAfter: hoy.AddDate(2, 0, 0)}
	der, err := x509.CreateCertificate(rand.Reader, cert, ca, csr.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestCertificadoPropio(t *testing.T) {
	sim := &arcaSimulado{}
	cl := sim.clientes(t)
	cl.Delegacion = false // como en producción: Facti no es representante de nadie
	// Ticket vigente para el CUIT de Martín (con su propio certificado no hace falta el WSAA en el test).
	ta, _ := json.Marshal(arca.TicketAcceso{Token: "T", Sign: "S", Expiracion: time.Now().Add(time.Hour).Format(time.RFC3339)})
	if err := os.WriteFile(filepath.Join(cl.Cfg.CacheDir, "ta-homologacion-20222222223-wsfe.json"), ta, 0o600); err != nil {
		t.Fatal(err)
	}
	mem := datos.NuevaMemoria()
	h := Nuevo(Opciones{Arca: func() (*ClientesArca, error) { return cl, nil }, Datos: FijarDatos(mem), Auth: authFalso{},
		PuntoVenta: 3, Ahora: func() time.Time { return hoy }, Categorias: escalaFija{}})
	for _, u := range []struct {
		cuit    string
		headers []string
	}{{"20-11111111-2", comoLucia}, {"20-22222222-3", comoMartin}} {
		if res, j := pedir(t, h, "PUT", "/cuenta/cuit", `{"cuit":"`+u.cuit+`"}`, u.headers...); res.StatusCode != 200 {
			t.Fatalf("CUIT: %d %v", res.StatusCode, j)
		}
	}

	// Lucía es la dueña del certificado de Facti: factura sin cargar uno.
	if _, j := pedir(t, h, "GET", "/cuenta/certificado", "", comoLucia...); j["estado"] != "listo" {
		t.Errorf("Lucía: %v", j)
	}
	if res, j := pedir(t, h, "POST", "/facturas", facturaLumen, comoLucia...); res.StatusCode != 200 {
		t.Fatalf("emitir Lucía: %d %v", res.StatusCode, j)
	}

	// Martín no puede facturar con el certificado de Facti.
	if res, j := pedir(t, h, "POST", "/facturas", facturaLumen, comoMartin...); res.StatusCode != 409 || j["error"] != "falta_certificado" {
		t.Fatalf("Martín sin certificado: %d %v", res.StatusCode, j)
	}
	if _, j := pedir(t, h, "GET", "/cuenta/certificado", "", comoMartin...); j["estado"] != "sin_pedido" || j["alias"] != "facti" {
		t.Errorf("estado inicial: %v", j)
	}
	if res, j := pedir(t, h, "PUT", "/cuenta/certificado", `{"certificado":"x"}`, comoMartin...); res.StatusCode != 400 || j["error"] != "falta_pedido" {
		t.Errorf("subir sin pedido: %d %v", res.StatusCode, j)
	}

	// Pide el certificado: el mismo pedido si lo baja dos veces.
	_, j := pedir(t, h, "POST", "/cuenta/certificado/pedido", "", comoMartin...)
	pedido, _ := j["pedido"].(string)
	if _, j2 := pedir(t, h, "POST", "/cuenta/certificado/pedido", "", comoMartin...); j2["pedido"] != pedido || j["archivo"] != "facti-20222222223.csr" {
		t.Fatalf("pedido: %v / %v", j, j2)
	}
	b, _ := pem.Decode([]byte(pedido))
	csr, _ := x509.ParseCertificateRequest(b.Bytes)
	if csr == nil || csr.Subject.SerialNumber != "CUIT 20222222223" || csr.Subject.CommonName != "facti" {
		t.Fatalf("sujeto del pedido: %+v", csr)
	}
	// La clave no se guarda en claro.
	guardado, _ := mem.Certificado(t.Context(), 2)
	if guardado == nil || len(guardado.ClaveCifrada) == 0 || string(guardado.ClaveCifrada[:5]) == "-----" {
		t.Fatalf("clave guardada: %+v", guardado)
	}
	if _, j := pedir(t, h, "GET", "/cuenta/certificado", "", comoMartin...); j["estado"] != "pedido" {
		t.Errorf("estado con pedido: %v", j)
	}

	// Un certificado de otra clave no sirve.
	_, otroCSR, _ := arca.GenerarPedido("20222222223", "MARTIN")
	malo := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: firmarComoArca(t, string(otroCSR))})
	cuerpo, _ := json.Marshal(map[string]string{"certificado": string(malo)})
	if res, j := pedir(t, h, "PUT", "/cuenta/certificado", string(cuerpo), comoMartin...); res.StatusCode != 400 || j["error"] != "certificado_invalido" {
		t.Errorf("certificado de otra clave: %d %v", res.StatusCode, j)
	}

	// El que devuelve ARCA (en DER, como lo sube la web: base64) sí.
	cuerpo, _ = json.Marshal(map[string]string{"certificado": base64.StdEncoding.EncodeToString(firmarComoArca(t, pedido))})
	if res, j := pedir(t, h, "PUT", "/cuenta/certificado", string(cuerpo), comoMartin...); res.StatusCode != 200 || j["estado"] != "listo" || j["vence"] != "2028-10-22" {
		t.Fatalf("subir certificado: %d %v", res.StatusCode, j)
	}
	if res, j := pedir(t, h, "POST", "/facturas", facturaLumen, comoMartin...); res.StatusCode != 200 {
		t.Fatalf("emitir Martín con su certificado: %d %v", res.StatusCode, j)
	}
}

func TestCifradoDeClaves(t *testing.T) {
	k, err := claveCertificados("", []byte("clave de facti"))
	if err != nil || len(k) != 32 {
		t.Fatalf("derivada: %v %d", err, len(k))
	}
	c, _ := cifrar(k, []byte("secreto"))
	if p, err := descifrar(k, c); err != nil || string(p) != "secreto" {
		t.Fatalf("ida y vuelta: %q %v", p, err)
	}
	otra, _ := claveCertificados(base64.StdEncoding.EncodeToString(make([]byte, 32)), nil)
	if _, err := descifrar(otra, c); err == nil {
		t.Error("descifró con otra clave")
	}
	if _, err := claveCertificados("corta", nil); err == nil {
		t.Error("aceptó una clave inválida")
	}
}
