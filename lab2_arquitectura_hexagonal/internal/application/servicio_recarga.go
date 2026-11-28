package aplication

import (
	"context"
	"fmt"
	"regexp"

	"transaccion.go/lab2_arquitectura_hexagonal/internal/ports"
)

var e164Regex = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

type ServicioRecarga struct {
	repo      ports.RepositorioTransacciones
	pasarela  ports.PasarelaPago
	auditoria ports.NotificadorAuditoria
}

func NuevoServicioRecarga(
	repo ports.RepositorioTransacciones,
	pasarela ports.PasarelaPago,
	auditoria ports.NotificadorAuditoria,
) *ServicioRecarga {
	return &ServicioRecarga{
		repo:      repo,
		pasarela:  pasarela,
		auditoria: auditoria,
	}
}

func (s *ServicioRecarga) EjecutarRecarga(ctx context.Context, idempotencyKey string, telefono string, monto float64) (*ports.Transaccion, error) {
	if !e164Regex.MatchString(telefono) {
		_ = s.auditoria.RegistrarEvento(ctx, fmt.Sprintf("Recarga rechazada por E.164 inválido [tel=%s, key=%s]", telefono, idempotencyKey))
		return nil, fmt.Errorf("número inválido para formato E.164: %s", telefono)
	}

	txExistente, err := s.repo.BuscarPorIdempotencia(ctx, idempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("error consultando idempotencia: %w", err)
	}
	if txExistente != nil {
		return txExistente, nil
	}

	referencia, err := s.pasarela.ProcesarCobro(ctx, monto)
	if err != nil {
		_ = s.auditoria.RegistrarEvento(ctx, fmt.Sprintf("Recarga fallida [key=%s]: %v", idempotencyKey, err))
		return nil, fmt.Errorf("error al procesar cobro: %w", err)
	}

	tx := &ports.Transaccion{
		ID:                referencia,
		LlaveIdempotencia: idempotencyKey,
		Monto:             monto,
		Estado:            "COMPLETADA",
	}
	if err := s.repo.Guardar(ctx, tx); err != nil {
		return nil, fmt.Errorf("error guardando transacción: %w", err)
	}

	_ = s.auditoria.RegistrarEvento(ctx, fmt.Sprintf("Recarga completada [id=%s, tel=%s, key=%s, monto=%.2f]", tx.ID, telefono, idempotencyKey, monto))

	return tx, nil
}
