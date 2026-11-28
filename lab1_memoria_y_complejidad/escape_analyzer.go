package main

import (
	"fmt"
	"time"
)

type Sesion5G struct {
	IDAbonado uint64
	IMSI      string
	CeldaID   uint32
	Latencia  float64
	Activa    bool
}

func CrearEnStackPorValor(id uint64, imsi string, celda uint32) Sesion5G {
	s := Sesion5G{
		IDAbonado: id,
		IMSI:      imsi,
		CeldaID:   celda,
		Latencia:  4.2,
		Activa:    true,
	}
	return s
}

func CrearConEscapeAlHeap(id uint64, imsi string, celda uint32) *Sesion5G {
	s := &Sesion5G{
		IDAbonado: id,
		IMSI:      imsi,
		CeldaID:   celda,
		Latencia:  4.2,
		Activa:    true,
	}
	return s
}

func buscarLineal(abonados []Sesion5G, objetivo uint64) bool {
	for i := range abonados {
		if abonados[i].IDAbonado == objetivo {
			return true
		}
	}
	return false
}

func buscarEnMapa(indice map[uint64]Sesion5G, objetivo uint64) bool {
	_, existe := indice[objetivo]
	return existe
}

func main() {
	const totalAbonados = 100_000
	const totalBusquedas = 1_000

	sesionStack := CrearEnStackPorValor(1001, "734010000001001", 501)
	sesionHeap := CrearConEscapeAlHeap(1002, "734010000001002", 502)
	fmt.Printf("Sesion stack ID=%d | Sesion heap ID=%d\n", sesionStack.IDAbonado, sesionHeap.IDAbonado)

	lote := make([]Sesion5G, totalAbonados)
	indice := make(map[uint64]Sesion5G, totalAbonados)

	for i := 0; i < totalAbonados; i++ {
		id := uint64(i + 1)
		s := CrearEnStackPorValor(id, fmt.Sprintf("73401%010d", id), uint32(i%256))
		lote[i] = s
		indice[id] = s
	}

	objetivos := make([]uint64, totalBusquedas)
	for i := 0; i < totalBusquedas; i++ {
		if i%10 == 0 {
			objetivos[i] = uint64(totalAbonados + i + 1)
		} else {
			objetivos[i] = uint64(((i * 97) % totalAbonados) + 1)
		}
	}

	encontradosLineal := 0
	inicioLineal := time.Now()
	for _, id := range objetivos {
		if buscarLineal(lote, id) {
			encontradosLineal++
		}
	}
	duracionLinealUs := float64(time.Since(inicioLineal).Microseconds())

	encontradosMapa := 0
	inicioMapa := time.Now()
	for _, id := range objetivos {
		if buscarEnMapa(indice, id) {
			encontradosMapa++
		}
	}
	duracionMapaUs := float64(time.Since(inicioMapa).Microseconds())

	fmt.Printf("\nResultados (N=%d abonados, %d busquedas):\n", totalAbonados, totalBusquedas)
	fmt.Printf("- Busqueda lineal O(n): %.2f µs (encontrados: %d)\n", duracionLinealUs, encontradosLineal)
	fmt.Printf("- Mapa hash O(1):     %.2f µs (encontrados: %d)\n", duracionMapaUs, encontradosMapa)
}
