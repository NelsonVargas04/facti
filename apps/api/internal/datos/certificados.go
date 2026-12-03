package datos

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Certificado de ARCA propio de la cuenta. La clave privada viene cifrada desde el servidor:
// la base nunca la ve en claro.
type Certificado struct {
	Cuit         string
	ClaveCifrada []byte
	Pedido       string // CSR en PEM, para subir en ARCA
	Certificado  string // PEM que devuelve ARCA; "" mientras no lo suba
	Vence        time.Time
}

// Certificados guarda el certificado de cada cuenta (uno por cuenta).
type Certificados interface {
	// GuardarCertificado lo crea o lo reemplaza.
	GuardarCertificado(ctx context.Context, cuentaID int64, c Certificado) error
	// Certificado devuelve nil si la cuenta todavía no pidió uno.
	Certificado(ctx context.Context, cuentaID int64) (*Certificado, error)
}

func (m *Memoria) GuardarCertificado(_ context.Context, cuentaID int64, c Certificado) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.certificados == nil {
		m.certificados = map[int64]Certificado{}
	}
	c.ClaveCifrada = append([]byte(nil), c.ClaveCifrada...)
	m.certificados[cuentaID] = c
	return nil
}

func (m *Memoria) Certificado(_ context.Context, cuentaID int64) (*Certificado, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.certificados[cuentaID]
	if !ok {
		return nil, nil
	}
	return &c, nil
}

func (p *Postgres) GuardarCertificado(ctx context.Context, cuentaID int64, c Certificado) error {
	var cert *string
	var vence *time.Time
	if c.Certificado != "" {
		cert, vence = &c.Certificado, &c.Vence
	}
	_, err := p.pool.Exec(ctx, `
		insert into facti.certificados (cuenta_id, cuit, clave_cifrada, pedido, certificado, vence)
		values ($1, $2, $3, $4, $5, $6)
		on conflict (cuenta_id) do update
		set cuit = excluded.cuit, clave_cifrada = excluded.clave_cifrada, pedido = excluded.pedido,
		    certificado = excluded.certificado, vence = excluded.vence, actualizado_en = now()`,
		cuentaID, c.Cuit, c.ClaveCifrada, c.Pedido, cert, vence)
	return err
}

func (p *Postgres) Certificado(ctx context.Context, cuentaID int64) (*Certificado, error) {
	var c Certificado
	var cert *string
	var vence *time.Time
	err := p.pool.QueryRow(ctx, `
		select cuit, clave_cifrada, pedido, certificado, vence from facti.certificados where cuenta_id = $1`, cuentaID).
		Scan(&c.Cuit, &c.ClaveCifrada, &c.Pedido, &cert, &vence)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if cert != nil {
		c.Certificado = *cert
	}
	if vence != nil {
		c.Vence = *vence
	}
	return &c, nil
}
