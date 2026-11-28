package main

import (
	"context"
	"fmt"

	aplication "transaccion.go/lab2_arquitectura_hexagonal/internal/application"
	"transaccion.go/lab2_arquitectura_hexagonal/internal/ports"
)

type repoSimple struct {
	datos map[string]*ports.Transaccion
}

func (r *repoSimple) BuscarPorIdempotencia(ctx context.Context, llave string) (*ports.Transaccion, error) {
	return r.datos[llave], nil
}

func (r *repoSimple) Guardar(ctx context.Context, tx *ports.Transaccion) error {
	r.datos[tx.LlaveIdempotencia] = tx
	return nil
}

type pasarelaSimple struct {
	cobros int
}

func (p *pasarelaSimple) ProcesarCobro(ctx context.Context, monto float64) (string, error) {
	p.cobros++
	return fmt.Sprintf("REF-%d", p.cobros), nil
}

type auditoriaSimple struct{}

func (a *auditoriaSimple) RegistrarEvento(ctx context.Context, msg string) error {
	fmt.Println("[AUDITORIA]", msg)
	return nil
}

func main() {
	ctx := context.Background()

	repo := &repoSimple{datos: make(map[string]*ports.Transaccion)}
	pasarela := &pasarelaSimple{}
	auditoria := &auditoriaSimple{}

	servicio := aplication.NuevoServicioRecarga(repo, pasarela, auditoria)

	tx, err := servicio.EjecutarRecarga(ctx, "k1", "+584121234567", 10)
	fmt.Println("(a) Exito:", tx, err)

	_, err = servicio.EjecutarRecarga(ctx, "k2", "04121234567", 10)
	fmt.Println("(b) Rechazo E.164:", err)

	antes := pasarela.cobros
	for i := 1; i <= 3; i++ {
		r, _ := servicio.EjecutarRecarga(ctx, "k3", "+584149876543", 20)
		fmt.Printf("(c) Intento %d -> ID: %s\n", i, r.ID)
	}
	fmt.Println("Cobros reales en (c):", pasarela.cobros-antes)
}
