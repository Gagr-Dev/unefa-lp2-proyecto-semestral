Integrantes:
Gabriel Gonzalez C.I: 31.445.815
Wilfrido Silva C.I: 30.155.261 
# Proyecto Integrador Semestral — Fase 1 (Primer Corte)

**Universidad Nacional Experimental Politécnica de la Fuerza Armada Nacional Bolivariana (UNEFA)**  
**Carrera:** Ingeniería de Sistemas | **Asignatura:** Lenguaje de Programación II | **Sección:** 05S-2629-D1  
**Docente:** Ing. Alonzo de Jesús Centeno Sánchez | **Período:** 2-2026

## Integrantes
- **Gabriel Gonzalez** — C.I: 31.445.815
- **Wilfrido Silva** — C.I: 30.155.261

---

## 1. Resumen Ejecutivo y Arquitectura General (Modelo C4)

Este repositorio integra los cuatro módulos prácticos del Primer Corte orientados a una plataforma convergente **TelCo / FinTech 5G**, abarcando desde la representación física de registros en memoria RAM hasta interfaces web reactivas y motores backend políglotas concurrentes.

### Diagrama C4 — Nivel 1 y 2 (Contexto y Contenedores)

```mermaid
flowchart TB
    Operador["Operador NOC / Cliente Móvil<br/>(Web / API Consumer)"]

    subgraph Plataforma["Plataforma Convergente TelCo / FinTech 5G"]
        Lab3["Lab 3: Dashboard Telemetría 5G<br/>(Next.js 15 React 19 VDOM / Svelte 5 Runes AOT)"]
        Lab2["Lab 2: Pasarela de Recarga Hexagonal<br/>(Go + OpenAPI 3.1 + RFC 7231 + Idempotency-Key)"]
        Lab4["Lab 4: Motor Backend Políglota<br/>(Rust Antifraude + Go Worker Pool + Node/Python/PHP)"]
        Lab1["Lab 1: Perfilador CDR y Telemetría<br/>(C11/C17 Struct Packing + Go Escape Analysis)"]
    end

    Banco["Pasarela Bancaria Externa<br/>(Cobros y Referencias)"]

    Operador -->|HTTPS / UI| Lab3
    Operador -->|POST/PUT/GET /v1/topups| Lab2
    Lab2 -->|Cobrar| Banco
    Lab2 -->|Auditoría / Riesgo / Tarifas| Lab4
    Lab1 -.->|Modelado CDR y Complejidad| Lab4
```

### Diagrama C4 — Nivel 3 (Componentes de la Pasarela Hexagonal — Lab 2)

```mermaid
flowchart LR
    Main["cmd/api/main.go<br/>(Composition Root)"] --> App["application/ServicioRecarga<br/>(EjecutarRecarga + Idempotencia)"]
    App --> Ports["ports/interfaces.go<br/>(RepositorioTransacciones,<br/>PasarelaPagoBancaria,<br/>NotificadorAuditoria)"]
    App --> Domain["domain/TransaccionRecarga<br/>(Entidad Pura I = 0,<br/>Regex ITU-T E.164, Estados)"]
    Adapters["adapters/memory_adapter.go<br/>(RepoMemoria, PasarelaSimulada,<br/>AuditoriaConsola)"] -.->|Implementa| Ports
    Main --> Adapters
```

---

## 2. Informe Técnico y Métricas Empíricas por Ejercicio

### Ejercicio 1: Perfilado Físico-Lógico de Memoria, Struct Padding, Escape Analysis y Big-O

*Ubicación:* [`lab1_memoria_y_complejidad/`](lab1_memoria_y_complejidad/)

#### 2.1 Alineación y Struct Padding en C (`cdr_memory_profiler.c`)
Compilado con `gcc -Wall -Wextra -Werror -O0` (GCC 16.2.0, **0 advertencias**):

| Estructura | Orden de Campos | `sizeof()` | Desperdicio por Padding | Registros por Línea L1 (64 B) | RAM para $10{,}000{,}000$ Registros |
| :--- | :--- | :---: | :---: | :---: | :---: |
| `struct CDR_Desalineado` | Intercalado (`1B, 8B, 1B, 4B, 1B, 2B`) | **32 bytes** | 15 bytes (46.88%) | 2 registros | **320.00 MB** ($320{,}000{,}000\text{ B}$) |
| `struct CDR_Optimizado` | Descendente (`8B, 4B, 2B, 1B, 1B, 1B`) | **24 bytes** | 7 bytes (29.17%) | 2 registros (48 B útiles / 16 B libres; 8 registros cada 3 líneas) | **240.00 MB** ($240{,}000{,}000\text{ B}$) |

- **Ahorro neto en $10{,}000{,}000$ CDRs:** **$80{,}000{,}000\text{ bytes}$ ($76.29\text{ MiB}$, reducción del $25\%$)**.
- **Desplazamientos (`offsetof`) verificados:**
  - `CDR_Desalineado`: `tipo_red=0`, `imsi_abonado=8`, `bandera_roaming=16`, `celda_id=20`, `codigo_estado=24`, `puerto_origen=26`.
  - `CDR_Optimizado`: `imsi_abonado=0`, `celda_id=8`, `puerto_origen=12`, `tipo_red=14`, `bandera_roaming=15`, `codigo_estado=16`.
- **Árbol de Fallos (FTA) e Ishikawa:** Documentado en [`fta_buffer_overflow.md`](lab1_memoria_y_complejidad/fta_buffer_overflow.md).

#### 2.2 Escape Analysis y Benchmark $O(n)$ vs $O(1)$ en Go (`escape_analyzer.go`)
Ejecutado con Go `1.27.4` (`-gcflags="-m"`):
- `CrearEnStackPorValor() Sesion5G`: retorna por valor, evitando asignar el struct en el Heap.
- `CrearConEscapeAlHeap() *Sesion5G`: el compilador reporta `&Sesion5G{...} escapes to heap` porque el puntero sobrevive al marco de pila de la función constructora.

| Algoritmo de Búsqueda ($N = 100{,}000$ abonados, $1{,}000$ consultas) | Complejidad | Tiempo Medido ($\mu\text{s}$) | Coincidencias |
| :--- | :---: | :---: | :---: |
| Búsqueda lineal sobre slice (`buscarLineal`) | $O(n)$ | **58,111.00 µs** | 900 |
| Índice Hash Map (`buscarEnMapa`) | $O(1)$ | **0.00 µs** (< 1 µs/op) | 900 |

---

### Ejercicio 2: Pasarela de Recarga en Arquitectura Hexagonal + OpenAPI 3.1

*Ubicación:* [`lab2_arquitectura_hexagonal/`](lab2_arquitectura_hexagonal/)

- **Contrato Normativo ([`openapi_topup.yaml`](lab2_arquitectura_hexagonal/contracts/openapi_topup.yaml)):** OpenAPI `3.1.0` con `POST /v1/topups` (cabecera obligatoria `Idempotency-Key` UUID v4), `PUT /v1/topups/{transaction_id}` (idempotente según RFC 7231), `GET /v1/topups/{transaction_id}`, montos enteros en centavos (`minimum: 100`) y respuestas `200`, `201`, `400`, `409`, `422`.
- **Dominio Puro ([`transaccion.go`](lab2_arquitectura_hexagonal/internal/domain/transaccion.go)):** Índice de inestabilidad $I = C_e / (C_a + C_e) = 0$ (solo importa biblioteca estándar `errors`, `regexp`, `time`). Valida formato ITU-T E.164 (`^\+[1-9]\d{6,14}$`), monto entero `int64` estrictamente positivo y máquina de estados (`PENDIENTE` $\to$ `APROBADA` / `RECHAZADA`).
- **Puertos y Caso de Uso ([`interfaces.go`](lab2_arquitectura_hexagonal/internal/ports/interfaces.go), [`servicio_recarga.go`](lab2_arquitectura_hexagonal/internal/application/servicio_recarga.go)):** Inyección por interfaces (DIP) y control de idempotencia previo al cobro bancario.

---

### Ejercicio 3: Desarrollo Web Reactivo Comparado (React 19 vs Svelte 5)

*Ubicación:* [`lab3_frontend_reactivo/`](lab3_frontend_reactivo/)

- **Presupuesto de Cuadro (Frame Budget):**
  $$\text{Presupuesto}_{60\text{ Hz}} = \frac{1000\text{ ms}}{60} \approx 16.67\text{ ms} \qquad \text{Presupuesto}_{120\text{ Hz}} = \frac{1000\text{ ms}}{120} \approx 8.33\text{ ms}$$

| Criterio de Auditoría | Next.js 15 / React 19 ([`TelemetryPanelClient.tsx`](lab3_frontend_reactivo/nextjs_react19_vdom/TelemetryPanelClient.tsx)) | Svelte 5 Runes AOT ([`+page.svelte`](lab3_frontend_reactivo/svelte5_runes_aot/+page.svelte)) |
| :--- | :--- | :--- |
| Primitivas Reactivas | `"use client"`, `useState`, `useMemo` | `$state<CellTelemetryDTO[]>`, `$derived.by` |
| Complejidad de Actualización | $O(N)$ por reconciliación / VDOM Diffing | $O(1)$ mediante grafo DAG de señales compilado AOT |
| Tamaño Estimado de Bundle JS | 42 kB – 48 kB (comprimido) | 2 kB – 4 kB (comprimido) |
| Hidratación e Impacto en INP | Moderado a alto (reconstrucción de árbol virtual) | Bajo / Óptimo (enlace directo sobre DOM) |

Ver detalle completo en [`comparativa_web_vitals.md`](lab3_frontend_reactivo/comparativa_web_vitals.md).

---

### Ejercicio 4: Motor Backend Políglota de Alto Rendimiento

*Ubicación:* [`lab4_backend_poliglota/`](lab4_backend_poliglota/)

| Módulo | Lenguaje / Runtime | Modelo de Memoria y Concurrencia | Resultado Verificado |
| :--- | :--- | :--- | :--- |
| [`motor_antifraude.rs`](lab4_backend_poliglota/rust_antifraude/motor_antifraude.rs) | Rust `1.99.1` (`rustc -O`) | Zero-Copy con lifetime `<'a>`, 4 hilos `std::thread::spawn`, `Arc<Mutex<EstadisticasRiesgo>>` | **OK** — 12 transacciones auditadas, 6 alertas, monto sospechoso `1435000` centavos |
| [`worker_pool.go`](lab4_backend_poliglota/go_worker_pool/worker_pool.go) | Go `1.27.4` (`-race`) | Worker Pool CSP ($W=4$), canales direccionales, `sync.WaitGroup`, `atomic.Int64` | **OK** — 8 transacciones procesadas, 3 rechazadas, **0 Data Races** |
| [`node_crypto_worker.mjs`](lab4_backend_poliglota/runtimes_alto_nivel/node_crypto_worker.mjs) | Node.js `v26.13.1` | `node:worker_threads` + `pbkdf2Sync` (400,000 iteraciones SHA-256) fuera del Event Loop `libuv` | **OK** — Hash calculado en **96.47 ms** con 1 tick libre en Event Loop |
| [`python_async_validator.py`](lab4_backend_poliglota/runtimes_alto_nivel/python_async_validator.py) | Python `3.13.0` | `asyncio.gather` + `@dataclass(slots=True, frozen=True)` + `typing` estricto | **OK** — Lote de 5 transacciones validado en **159.15 ms** (vs ~750 ms secuencial) |
| [`php_jit_tariff_engine.php`](lab4_backend_poliglota/runtimes_alto_nivel/php_jit_tariff_engine.php) | PHP `8.3.36` | `declare(strict_types=1)`, Backed `enum TipoRed: string`, `readonly class`, `match` | **OK** — 4 redes calculadas (`interna`, `nacional`, `internacional`, `cripto`) |

---

## 3. Guía de Ejecución y Verificación

### Con `Makefile` (Linux / WSL / Git Bash / MinGW Make)
```bash
make all      # Ejecuta la verificación de los 4 ejercicios
make lab1     # Compila C (-Wall -Wextra -Werror) y ejecuta Escape Analysis + Big-O en Go
make lab2     # Ejecuta go vet y la simulación de pasarela hexagonal
make lab3     # Verifica tipos TypeScript del componente React 19
make lab4     # Compila Rust (-O), corre Go (-race) y ejecuta Node.js, Python y PHP
make clean    # Elimina binarios compilados
```

### Comandos Individuales
```bash
# Ejercicio 1
gcc -Wall -Wextra -Werror -O0 lab1_memoria_y_complejidad/cdr_memory_profiler.c -o cdr_profiler && ./cdr_profiler
go build -gcflags="-m" lab1_memoria_y_complejidad/escape_analyzer.go
go run lab1_memoria_y_complejidad/escape_analyzer.go

# Ejercicio 2
cd lab2_arquitectura_hexagonal && go vet ./... && go run ./cmd/api/main.go

# Ejercicio 4
rustc -O lab4_backend_poliglota/rust_antifraude/motor_antifraude.rs -o motor_antifraude && ./motor_antifraude
go run -race lab4_backend_poliglota/go_worker_pool/worker_pool.go
node lab4_backend_poliglota/runtimes_alto_nivel/node_crypto_worker.mjs
python3 lab4_backend_poliglota/runtimes_alto_nivel/python_async_validator.py
php lab4_backend_poliglota/runtimes_alto_nivel/php_jit_tariff_engine.php
```
