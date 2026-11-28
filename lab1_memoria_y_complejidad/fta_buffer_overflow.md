# Análisis de Fallos: Desbordamiento de Pila (Buffer Overflow) y Corrupción del Registro `RIP`

Este documento modela las causas raíz y la propagación lógica de un incidente de corrupción del puntero de instrucción (`RIP` en arquitectura x86-64) provocado por un desbordamiento de búfer en el `Stack`.

---

## 1. Diagrama de Ishikawa (Causa-Efecto)

```mermaid
flowchart LR
    subgraph Causas["Categorías de Causa Raíz"]
        M1["<b>Código / Implementación</b><br/>- Uso de funciones inseguras (strcpy, gets, sprintf)<br/>- Ausencia de verificación de límites (bounds checking)<br/>- Aritmética de punteros sin validación"]
        M2["<b>Compilador / Build</b><br/>- Stack Canaries deshabilitados (-fno-stack-protector)<br/>- Ejecución sin -Wall -Wextra -Werror<br/>- Falta de ASAN / UBSAN en pruebas"]
        M3["<b>Sistema Operativo / Hardware</b><br/>- ASLR deshabilitado<br/>- Pila ejecutable (sin bit NX / DEP)<br/>- Crecimiento descendente del Stack hacia RIP"]
        M4["<b>Entradas / Datos</b><br/>- Payload externo no sanitizado<br/>- Longitud de trama mayor al búfer reservado<br/>- Falta de validación de tamaño en frontera"]
    end

    Efecto(["<b>INCIDENTE CRÍTICO</b><br/>Corrupción del registro RIP<br/>y secuestro del flujo de ejecución"])

    M1 --> Efecto
    M2 --> Efecto
    M3 --> Efecto
    M4 --> Efecto
```

---

## 2. Árbol de Fallos (FTA — Fault Tree Analysis)

El evento tope ocurre únicamente si concurren las condiciones de escritura fuera de límites y la ausencia o evasión de mitigaciones en el marco de pila (`Stack Frame`).

```mermaid
flowchart TD
    TOP["<b>EVENTO TOPE</b><br/>Corrupción de RIP y Desvío de Flujo"]
    AND1{{"<b>Compuerta AND</b>"}}
    OR1{{"<b>Compuerta OR</b>"}}
    AND2{{"<b>Compuerta AND</b>"}}
    OR2{{"<b>Compuerta OR</b>"}}

    E1["Sobrescritura de la dirección<br/>de retorno guardada en el Stack"]
    E2["Ausencia o evasión de<br/>protecciones de pila"]

    C1["Entrada externa supera<br/>el tamaño del búfer local"]
    C2["Copia en memoria sin<br/>comprobación de límites"]

    B1["Función insegura<br/>(gets / strcpy / memcpy sin n)"]
    B2["Error de cálculo en<br/>tamaño de índice o bucle"]

    P1["Stack Canary desactivado<br/>(-fno-stack-protector)"]
    P2["Bit NX / ASLR inactivo o<br/>dirección filtrada"]

    TOP --> AND1
    AND1 --> E1
    AND1 --> E2

    E1 --> AND2
    AND2 --> C1
    AND2 --> C2

    C2 --> OR1
    OR1 --> B1
    OR1 --> B2

    E2 --> OR2
    OR2 --> P1
    OR2 --> P2
```
