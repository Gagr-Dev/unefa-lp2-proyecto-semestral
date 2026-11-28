import { Worker, isMainThread, parentPort, workerData } from 'node:worker_threads';
import { pbkdf2Sync } from 'node:crypto';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);

if (isMainThread) {
  console.log('[Main] Iniciando cálculo PBKDF2/SHA-256 en un Worker Thread...');
  const inicio = performance.now();

  // Temporizador para demostrar que el Event Loop (libuv) no se bloquea
  let ticks = 0;
  const monitor = setInterval(() => {
    ticks += 1;
    console.log(`[Main] Event Loop libre -> tick #${ticks}`);
  }, 50);

  const worker = new Worker(__filename, {
    workerData: {
      secreto: 'clave-transaccion-segura-2026',
      sal: 'unefa-lp2-salt',
      iteraciones: 400_000,
      longitud: 32,
      algoritmo: 'sha256',
    },
  });

  worker.on('message', (resultado) => {
    clearInterval(monitor);
    const duracionMs = (performance.now() - inicio).toFixed(2);
    console.log(`[Main] Hash recibido desde el Worker en ${duracionMs} ms:`);
    console.log(`       ${resultado.hash}`);
    console.log(`[Main] Ticks del Event Loop ejecutados mientras se calculaba: ${ticks}`);
  });

  worker.on('error', (err) => {
    clearInterval(monitor);
    console.error('[Main] Error en el Worker:', err);
  });
} else {
  const { secreto, sal, iteraciones, longitud, algoritmo } = workerData;
  const claveDerivada = pbkdf2Sync(secreto, sal, iteraciones, longitud, algoritmo);

  parentPort.postMessage({
    hash: claveDerivada.toString('hex'),
  });
}
