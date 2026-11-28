package domain

import (
	"errors"
	"regexp"
)

type EstadoTransaccion string

const (
	EstadoPendiente EstadoTransaccion = "PENDIENTE"
	EstadoAprobada  EstadoTransaccion = "APROBADA"
	EstadoRechazada EstadoTransaccion = "RECHAZADA"
)

var (
	ErrIDVacio            = errors.New("el id de la transacción es obligatorio")
	ErrIdempKeyVacio      = errors.New("la clave de idempotencia es obligatoria")
	ErrMSISDNInvalido     = errors.New("el msisdn no cumple con el formato internacional E.164")
	ErrMontoInvalido      = errors.New("el monto en centavos debe ser mayor a cero")
	ErrTransicionInvalida = errors.New("transición de estado no permitida: la transacción no está PENDIENTE")
)

var e164Regex = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

type TransaccionRecarga struct {
	id            string
	idempKey      string
	msisdn        string
	montoCentavos int64
	estado        EstadoTransaccion
}

func NuevaTransaccionRecarga(id, idempKey, msisdn string, montoCentavos int64) (TransaccionRecarga, error) {
	if id == "" {
		return TransaccionRecarga{}, ErrIDVacio
	}
	if idempKey == "" {
		return TransaccionRecarga{}, ErrIdempKeyVacio
	}
	if !e164Regex.MatchString(msisdn) {
		return TransaccionRecarga{}, ErrMSISDNInvalido
	}
	if montoCentavos <= 0 {
		return TransaccionRecarga{}, ErrMontoInvalido
	}
	return TransaccionRecarga{
		id:            id,
		idempKey:      idempKey,
		msisdn:        msisdn,
		montoCentavos: montoCentavos,
		estado:        EstadoPendiente,
	}, nil
}

func (t *TransaccionRecarga) Aprobar() error {
	if t.estado != EstadoPendiente {
		return ErrTransicionInvalida
	}
	t.estado = EstadoAprobada
	return nil
}

func (t *TransaccionRecarga) Rechazar() error {
	if t.estado != EstadoPendiente {
		return ErrTransicionInvalida
	}
	t.estado = EstadoRechazada
	return nil
}

func (t TransaccionRecarga) Estado() EstadoTransaccion {
	return t.estado
}
