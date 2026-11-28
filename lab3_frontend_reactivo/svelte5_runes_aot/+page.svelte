<script lang="ts">
  type CellTelemetryDTO = {
    cellId: string;
    latencyMs: number;
    packetLossPct: number;
    throughputMbps: number;
  };

  const WINDOW_SIZE = 30;
  const BURST_SIZE = 20;

  let packets = $state<CellTelemetryDTO[]>([]);
  let burstMs = $state<number | null>(null);

  let metrics = $derived.by(() => {
    if (packets.length === 0) return { avgLatency: 0, criticalCells: 0 };

    const sum = packets.reduce((acc, p) => acc + p.latencyMs, 0);
    const critical = packets.filter((p) => p.latencyMs > 50).length;

    return {
      avgLatency: Number((sum / packets.length).toFixed(1)),
      criticalCells: critical,
    };
  });

  function handleBurst() {
    const t0 = performance.now();

    const batch: CellTelemetryDTO[] = Array.from(
      { length: BURST_SIZE },
      (_, i) => ({
        cellId: `cell-${(i % 8) + 1}`,
        latencyMs: Number((10 + Math.random() * 65).toFixed(1)),
        packetLossPct: Number((Math.random() * 5).toFixed(2)),
        throughputMbps: Number((50 + Math.random() * 250).toFixed(1)),
      }),
    );

    packets = [...packets, ...batch].slice(-WINDOW_SIZE);
    burstMs = Number((performance.now() - t0).toFixed(2));
  }
</script>

<div>
  <button onclick={handleBurst}>Inyectar ráfaga</button>

  <p>Latencia promedio: {metrics.avgLatency} ms</p>
  <p>Celdas críticas (latencia mayor que 50 ms): {metrics.criticalCells}</p>
  <p>Última ráfaga: {burstMs !== null ? `${burstMs} ms` : "-"}</p>

  <ul>
    {#each packets as p, idx (idx)}
      <li>
        {p.cellId} | {p.latencyMs} ms | loss {p.packetLossPct}% | {p.throughputMbps}
        Mbps
      </li>
    {/each}
  </ul>
</div>
