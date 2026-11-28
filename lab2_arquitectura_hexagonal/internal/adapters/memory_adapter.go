package adapters

import (
	"context"
	"fmt"
	"sync"

	"lab2_arquitectura_hexagonal/internal/domain"
)

type RepoMemoria struct {
	mu          sync.RWMutex
	porIdempKey map[string]*domain.TransaccionRecarga
}

func NuevoRepoMemoria() *RepoMemoria {
	return &RepoMemoria{
		porIdempKey: make(map[string]*domain.TransaccionRecarga),
	}
}

func (r *RepoMemoria) BuscarPorIdempotencyKey(_ context.Context, idempotencyKey string) (*domain.TransaccionRecarga, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tx, ok := r.porIdempKey[idempotencyKey]
	return tx, ok, nil
}

func (r *RepoMemoria) Guardar(_ context.Context, tx *domain.TransaccionRecarga) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.porIdempKey[tx.IdempotencyKey] = tx
	return nil
}

type PasarelaSimulada struct {
	mu           sync.Mutex
	TotalCobros  int
	MontoCobrado int64
}

func (p *PasarelaSimulada) Cobrar(_ context.Context, tx *domain.TransaccionRecarga) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.TotalCobros++
	p.MontoCobrado += tx.MontoCentavos
	return fmt.Sprintf("BNK-%04d", p.TotalCobros), nil
}

type AuditoriaConsola struct{}

func (a *AuditoriaConsola) RegistrarEvento(_ context.Context, evento string, tx *domain.TransaccionRecarga, detalle string) error {
	id := "N/A"
	estado := "N/A"
	if tx != nil {
		id = tx.ID
		estado = string(tx.Estado)
	}
	fmt.Printf("  [AUDITORIA] evento=%s tx_id=%s estado=%s detalle=%s\n", evento, id, estado, detalle)
	return nil
}
