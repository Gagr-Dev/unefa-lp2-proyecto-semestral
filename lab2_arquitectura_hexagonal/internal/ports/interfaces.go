package ports

import (
	"context"

	"lab2_arquitectura_hexagonal/internal/domain"
)

type RepositorioTransacciones interface {
	BuscarPorIdempotencyKey(ctx context.Context, idempotencyKey string) (*domain.TransaccionRecarga, bool, error)
	Guardar(ctx context.Context, tx *domain.TransaccionRecarga) error
}

type PasarelaPagoBancaria interface {
	Cobrar(ctx context.Context, tx *domain.TransaccionRecarga) (referenciaExterna string, err error)
}

type NotificadorAuditoria interface {
	RegistrarEvento(ctx context.Context, evento string, tx *domain.TransaccionRecarga, detalle string) error
}
