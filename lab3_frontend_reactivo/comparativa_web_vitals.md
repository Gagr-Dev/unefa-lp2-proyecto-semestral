## 1. Presupuesto de Cuadro (Frame Budget)

El tiempo máximo disponible para procesar y dibujar cada fotograma sin lentitud se calcula dividiendo 1000 ms entre la tasa de refresco de la pantalla:

* **Tasa de refresco a 60 Hz (Estándar):**
  * **Presupuesto total:** 16.67 ms por cuadro.
  * **Uso del navegador (renderizado):** 4 ms a 6 ms.
  * **Margen libre para JavaScript:** 10 ms a 12 ms.

* **Tasa de refresco a 120 Hz (Alta fluidez):**
  * **Presupuesto total:** 8.33 ms por cuadro.
  * **Uso del navegador (renderizado):** 4 ms a 6 ms.
  * **Margen libre para JavaScript:** 2 ms a 4 ms.

---

## 2. Cuadro Comparativo Vertical: Svelte 5 vs. React

### Svelte 5 (`+page.svelte`)
* **Complejidad de actualización:** O(1) mediante DAG de señales. Actualiza directamente el texto exacto que cambió sin volver a ejecutar el componente.
* **Tamaño del bundle JS:** 2 kB a 4 kB (comprimido). Compila a JavaScript puro sin incluir un motor pesado.
* **Tiempo de hidratación:** Bajo. Conecta los eventos (`onclick`) y variables directamente sobre el HTML existente.
* **Impacto en INP:** Óptimo. Mantiene el hilo principal libre y cumple con holgura el límite de 8.33 ms a 120 Hz.

### React (`TelemetryPanelClient.tsx`)
* **Complejidad de actualización:** O(N) mediante VDOM Diffing. Re-ejecuta toda la función y compara los 30 elementos de la lista en memoria para detectar cambios.
* **Tamaño del bundle JS:** 42 kB a 48 kB (comprimido). Requiere enviar todo el núcleo de React y su reconciliador al cliente.
* **Tiempo de hidratación:** Moderado a alto. Reconstruye el árbol virtual en memoria y ejecuta los hooks antes de ser interactivo.
* **Impacto en INP:** Moderado. El trabajo de comparación consume mayor margen del presupuesto en pantallas de 120 Hz[cite: 1, 2].