package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Transaccion struct {
	ID     string
	MSISDN string
	Monto  int64
}

type ResultadoAuditoria struct {
	TxID     string
	WorkerID int
	Aprobada bool
	Detalle  string
}

type ProcesadorTransaccion interface {
	Procesar(tx Transaccion) ResultadoAuditoria
}

type AuditorBasico struct {
	Limite int64
}

func (a AuditorBasico) Procesar(tx Transaccion) ResultadoAuditoria {
	if tx.Monto > a.Limite {
		return ResultadoAuditoria{
			TxID:     tx.ID,
			Aprobada: false,
			Detalle:  "MONTO_EXCEDIDO",
		}
	}
	return ResultadoAuditoria{
		TxID:     tx.ID,
		Aprobada: true,
		Detalle:  "OK",
	}
}

func EjecutarWorkerPool(
	procesador ProcesadorTransaccion,
	jobs <-chan Transaccion,
	results chan<- ResultadoAuditoria,
	procesadas *atomic.Int64,
	rechazadas *atomic.Int64,
) {
	const numWorkers = 4
	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for tx := range jobs {
				res := procesador.Procesar(tx)
				res.WorkerID = workerID

				procesadas.Add(1)
				if !res.Aprobada {
					rechazadas.Add(1)
				}

				results <- res
			}
		}(w)
	}

	wg.Wait()
	close(results)
}

func main() {
	transacciones := []Transaccion{
		{ID: "TX-01", MSISDN: "+584141234567", Monto: 25000},
		{ID: "TX-02", MSISDN: "+584249876543", Monto: 150000},
		{ID: "TX-03", MSISDN: "+584125551234", Monto: 80000},
		{ID: "TX-04", MSISDN: "+584167778899", Monto: 200000},
		{ID: "TX-05", MSISDN: "+584141112233", Monto: 45000},
		{ID: "TX-06", MSISDN: "+584243334455", Monto: 100000},
		{ID: "TX-07", MSISDN: "+584126667788", Monto: 12500},
		{ID: "TX-08", MSISDN: "+584169990011", Monto: 310000},
	}

	jobs := make(chan Transaccion, len(transacciones))
	results := make(chan ResultadoAuditoria, len(transacciones))

	var procesadas atomic.Int64
	var rechazadas atomic.Int64

	auditor := AuditorBasico{Limite: 100000}

	for _, tx := range transacciones {
		jobs <- tx
	}
	close(jobs)

	EjecutarWorkerPool(auditor, jobs, results, &procesadas, &rechazadas)

	for res := range results {
		fmt.Printf("Worker %d -> %s: aprobada=%v (%s)\n", res.WorkerID, res.TxID, res.Aprobada, res.Detalle)
	}

	fmt.Printf("\nTotal procesadas: %d | Total rechazadas: %d\n", procesadas.Load(), rechazadas.Load())
}
