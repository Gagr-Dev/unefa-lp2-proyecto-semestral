package domain

import (
	"errors"
	"regexp"
	"time"
)

type EstadoTransaccion string

const (
	EstadoPendiente EstadoTransaccion = "PENDIENTE"
	EstadoAprobada  EstadoTransaccion = "APROBADA"
	EstadoRechazada EstadoTransaccion = "RECHAZADA"
)

var (
	ErrCamposRequeridos   = errors.New("id y clave de idempotencia son obligatorios")
	ErrMSISDNInvalido     = errors.New("el msisdn no cumple el estandar ITU-T E.164")
	ErrMontoInvalido      = errors.New("el monto en centavos debe ser estrictamente positivo")
	ErrTransicionInvalida = errors.New("transicion de estado no permitida")
)

var regexE164 = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

type TransaccionRecarga struct {
	ID             string
	IdempotencyKey string
	MSISDN         string
	MontoCentavos  int64
	Estado         EstadoTransaccion
	CreadaEn       time.Time
	ActualizadaEn  time.Time
}

func NuevaTransaccionRecarga(id, idempKey, msisdn string, montoCentavos int64) (*TransaccionRecarga, error) {
	if id == "" || idempKey == "" {
		return nil, ErrCamposRequeridos
	}
	if !regexE164.MatchString(msisdn) {
		return nil, ErrMSISDNInvalido
	}
	if montoCentavos <= 0 {
		return nil, ErrMontoInvalido
	}

	ahora := time.Now().UTC()
	return &TransaccionRecarga{
		ID:             id,
		IdempotencyKey: idempKey,
		MSISDN:         msisdn,
		MontoCentavos:  montoCentavos,
		Estado:         EstadoPendiente,
		CreadaEn:       ahora,
		ActualizadaEn:  ahora,
	}, nil
}

func (t *TransaccionRecarga) Aprobar() error {
	if t.Estado != EstadoPendiente {
		return ErrTransicionInvalida
	}
	t.Estado = EstadoAprobada
	t.ActualizadaEn = time.Now().UTC()
	return nil
}

func (t *TransaccionRecarga) Rechazar() error {
	if t.Estado != EstadoPendiente {
		return ErrTransicionInvalida
	}
	t.Estado = EstadoRechazada
	t.ActualizadaEn = time.Now().UTC()
	return nil
}
