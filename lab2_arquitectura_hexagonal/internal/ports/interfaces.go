package ports

import "context"

type Transaccion struct {
	ID                string
	LlaveIdempotencia string
	Monto             float64
	Estado            string
}

type RepositorioTransacciones interface {
	BuscarPorIdempotencia(ctx context.Context, llave string) (*Transaccion, error)
	Guardar(ctx context.Context, tx *Transaccion) error
}

type PasarelaPago interface {
	ProcesarCobro(ctx context.Context, monto float64) (referencias string, err error)
}

type NotificadorAuditoria interface {
	RegistrarEvento(ctx context.Context, mensaje string) error
}
