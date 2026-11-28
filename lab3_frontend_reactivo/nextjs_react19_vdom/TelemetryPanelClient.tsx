"use client";

import { useMemo, useState } from "react";

type TelemetryPacket = {
  cellId: string;
  latencyMs: number;
  packetLossPct: number;
  throughputMbps: number;
};

const WINDOW_SIZE = 30;
const BURST_SIZE = 20;

export default function TelemetryPanelClient() {
  const [packets, setPackets] = useState<TelemetryPacket[]>([]);
  const [burstMs, setBurstMs] = useState<number | null>(null);

  const { avgLatency, criticalCells } = useMemo(() => {
    if (packets.length === 0) return { avgLatency: 0, criticalCells: 0 };

    const sum = packets.reduce((acc, p) => acc + p.latencyMs, 0);
    const critical = packets.filter((p) => p.latencyMs > 50).length;

    return {
      avgLatency: Number((sum / packets.length).toFixed(1)),
      criticalCells: critical,
    };
  }, [packets]);

  function handleBurst() {
    const t0 = performance.now();

    const batch: TelemetryPacket[] = Array.from({ length: BURST_SIZE }, (_, i) => ({
      cellId: `cell-${(i % 8) + 1}`,
      latencyMs: Number((10 + Math.random() * 65).toFixed(1)),
      packetLossPct: Number((Math.random() * 5).toFixed(2)),
      throughputMbps: Number((50 + Math.random() * 250).toFixed(1)),
    }));

    setPackets((prev) => [...prev, ...batch].slice(-WINDOW_SIZE));
    setBurstMs(Number((performance.now() - t0).toFixed(2)));
  }

  return (
    <div>
      <button onClick={handleBurst}>Inyectar ráfaga</button>

      <p>Latencia promedio: {avgLatency} ms</p>
      <p>Celdas críticas (latencia mayor que 50 ms): {criticalCells}</p>
      <p>Última ráfaga: {burstMs !== null ? `${burstMs} ms` : "-"}</p>

      <ul>
        {packets.map((p, idx) => (
          <li key={idx}>
            {p.cellId} | {p.latencyMs} ms | loss {p.packetLossPct}% | {p.throughputMbps} Mbps
          </li>
        ))}
      </ul>
    </div>
  );
}