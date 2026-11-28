import asyncio
from dataclasses import dataclass
from time import perf_counter
from typing import Final, Literal


Moneda = Literal["VES", "USD", "EUR"]
MONEDAS_VALIDAS: Final[set[str]] = {"VES", "USD", "EUR"}
LIMITE_MAXIMO: Final[float] = 10_000.00


@dataclass(slots=True, frozen=True)
class Transaccion:
    id_tx: str
    cuenta_origen: str
    cuenta_destino: str
    monto: float
    moneda: Moneda


@dataclass(slots=True, frozen=True)
class ResultadoValidacion:
    id_tx: str
    valida: bool
    motivo: str


async def validar_transaccion(tx: Transaccion) -> ResultadoValidacion:
    """Simula una validación asíncrona (consulta de saldo, formato y límites)."""
    await asyncio.sleep(0.15) 
    
    if tx.monto <= 0:
        return ResultadoValidacion(tx.id_tx, False, "El monto debe ser mayor que cero")

    if tx.monto > LIMITE_MAXIMO:
        return ResultadoValidacion(tx.id_tx, False, f"Excede el límite de {LIMITE_MAXIMO:.2f}")

    if tx.cuenta_origen == tx.cuenta_destino:
        return ResultadoValidacion(tx.id_tx, False, "La cuenta origen y destino no pueden ser iguales")

    if tx.moneda not in MONEDAS_VALIDAS:
        return ResultadoValidacion(tx.id_tx, False, f"Moneda no soportada: {tx.moneda}")

    return ResultadoValidacion(tx.id_tx, True, "Transacción aprobada")


async def validar_lote(lote: list[Transaccion]) -> list[ResultadoValidacion]:
    """Valida todas las transacciones del lote de forma concurrente."""
    tareas = [validar_transaccion(tx) for tx in lote]
    return list(await asyncio.gather(*tareas))


async def main() -> None:
    lote: list[Transaccion] = [
        Transaccion("TX-001", "0102-001", "0105-009", 250.00, "USD"),
        Transaccion("TX-002", "0102-002", "0102-002", 120.00, "VES"),
        Transaccion("TX-003", "0134-010", "0108-044", 15_500.00, "EUR"),
        Transaccion("TX-004", "0105-021", "0134-088", -45.00, "USD"),
        Transaccion("TX-005", "0108-033", "0102-077", 890.50, "VES"),
    ]

    inicio = perf_counter()
    resultados = await validar_lote(lote)
    duracion = (perf_counter() - inicio) * 1000

    print(f"Lote de {len(lote)} transacciones validado concurrentemente en {duracion:.2f} ms:")
    for res in resultados:
        estado = "OK" if res.valida else "RECHAZADA"
        print(f" - [{estado}] {res.id_tx}: {res.motivo}")


if __name__ == "__main__":
    asyncio.run(main())
