package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"lab2_arquitectura_hexagonal/internal/adapters"
	"lab2_arquitectura_hexagonal/internal/application"
	"lab2_arquitectura_hexagonal/internal/domain"
)

func main() {
	ctx := context.Background()

	repo := adapters.NuevoRepoMemoria()
	pasarela := &adapters.PasarelaSimulada{}
	auditoria := &adapters.AuditoriaConsola{}

	servicio, err := application.NuevoServicioRecarga(repo, pasarela, auditoria)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== (a) Recarga exitosa ===")
	resA, errA := servicio.EjecutarRecarga(ctx, application.ComandoRecarga{
		ID:             "tx-001",
		IdempotencyKey: "11111111-1111-4111-8111-111111111111",
		MSISDN:         "+584121234567",
		MontoCentavos:  2500,
	})
	fmt.Printf("Error: %v | Estado: %s | Cobros acumulados: %d\n\n", errA, resA.Transaccion.Estado, pasarela.TotalCobros)

	fmt.Println("=== (b) Rechazo MSISDN invalido (no E.164) ===")
	_, errB := servicio.EjecutarRecarga(ctx, application.ComandoRecarga{
		ID:             "tx-002",
		IdempotencyKey: "22222222-2222-4222-8222-222222222222",
		MSISDN:         "04121234567",
		MontoCentavos:  2500,
	})
	fmt.Printf("Error: %v | Es ErrMSISDNInvalido: %v | Cobros acumulados: %d\n\n",
		errB, errors.Is(errB, domain.ErrMSISDNInvalido), pasarela.TotalCobros)

	fmt.Println("=== (c) Tres reintentos con misma Idempotency-Key ===")
	idempRepetida := "33333333-3333-4333-8333-333333333333"
	for intento := 1; intento <= 3; intento++ {
		resC, errC := servicio.EjecutarRecarga(ctx, application.ComandoRecarga{
			ID:             "tx-003",
			IdempotencyKey: idempRepetida,
			MSISDN:         "+584249876543",
			MontoCentavos:  5000,
		})
		fmt.Printf("Intento %d -> err=%v | tx_id=%s | estado=%s | reutilizada=%v | total_cobros_pasarela=%d\n",
			intento, errC, resC.Transaccion.ID, resC.Transaccion.Estado, resC.ReutilizadaPorIdemp, pasarela.TotalCobros)
	}
}
