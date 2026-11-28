package application

import (
	"context"
	"errors"
	"fmt"

	"lab2_arquitectura_hexagonal/internal/domain"
	"lab2_arquitectura_hexagonal/internal/ports"
)

var ErrDependenciaNula = errors.New("las dependencias del servicio no pueden ser nulas")

type ComandoRecarga struct {
	ID             string
	IdempotencyKey string
	MSISDN         string
	MontoCentavos  int64
}

type ResultadoRecarga struct {
	Transaccion         *domain.TransaccionRecarga
	ReutilizadaPorIdemp bool
	ReferenciaBancaria  string
}

type ServicioRecarga struct {
	repo      ports.RepositorioTransacciones
	pasarela  ports.PasarelaPagoBancaria
	auditoria ports.NotificadorAuditoria
}

func NuevoServicioRecarga(
	repo ports.RepositorioTransacciones,
	pasarela ports.PasarelaPagoBancaria,
	auditoria ports.NotificadorAuditoria,
) (*ServicioRecarga, error) {
	if repo == nil || pasarela == nil || auditoria == nil {
		return nil, ErrDependenciaNula
	}
	return &ServicioRecarga{
		repo:      repo,
		pasarela:  pasarela,
		auditoria: auditoria,
	}, nil
}

func (s *ServicioRecarga) EjecutarRecarga(ctx context.Context, cmd ComandoRecarga) (*ResultadoRecarga, error) {

	existente, encontrada, err := s.repo.BuscarPorIdempotencyKey(ctx, cmd.IdempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("error consultando idempotencia: %w", err)
	}
	if encontrada && existente != nil {
		_ = s.auditoria.RegistrarEvento(ctx, "IDEMPOTENCIA_REUTILIZADA", existente, "Se retorno transaccion previa sin nuevo cobro")
		return &ResultadoRecarga{
			Transaccion:         existente,
			ReutilizadaPorIdemp: true,
		}, nil
	}

	tx, err := domain.NuevaTransaccionRecarga(cmd.ID, cmd.IdempotencyKey, cmd.MSISDN, cmd.MontoCentavos)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Guardar(ctx, tx); err != nil {
		return nil, fmt.Errorf("error guardando transaccion pendiente: %w", err)
	}
	_ = s.auditoria.RegistrarEvento(ctx, "RECARGA_INICIADA", tx, "Transaccion creada en estado PENDIENTE")

	refBanco, errCobro := s.pasarela.Cobrar(ctx, tx)
	if errCobro != nil {
		_ = tx.Rechazar()
		_ = s.repo.Guardar(ctx, tx)
		_ = s.auditoria.RegistrarEvento(ctx, "RECARGA_RECHAZADA", tx, errCobro.Error())
		return &ResultadoRecarga{
			Transaccion:         tx,
			ReutilizadaPorIdemp: false,
		}, errCobro
	}

	if err := tx.Aprobar(); err != nil {
		return nil, err
	}
	if err := s.repo.Guardar(ctx, tx); err != nil {
		return nil, fmt.Errorf("error guardando transaccion aprobada: %w", err)
	}
	_ = s.auditoria.RegistrarEvento(ctx, "RECARGA_APROBADA", tx, "Ref banco: "+refBanco)

	return &ResultadoRecarga{
		Transaccion:         tx,
		ReutilizadaPorIdemp: false,
		ReferenciaBancaria:  refBanco,
	}, nil
}
