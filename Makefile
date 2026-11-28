.PHONY: all lab1 lab2 lab3 lab4 clean

all: lab1 lab2 lab3 lab4

lab1:
	@echo "=== [LAB 1] Perfilado de Memoria en C ==="
	gcc -Wall -Wextra -Werror -O0 lab1_memoria_y_complejidad/cdr_memory_profiler.c -o cdr_profiler && ./cdr_profiler
	@echo "=== [LAB 1] Escape Analysis y Benchmark Big-O en Go ==="
	go build -gcflags="-m" -o escape_analyzer lab1_memoria_y_complejidad/escape_analyzer.go
	go run lab1_memoria_y_complejidad/escape_analyzer.go

lab2:
	@echo "=== [LAB 2] Arquitectura Hexagonal y Pasarela de Recarga ==="
	cd lab2_arquitectura_hexagonal && go vet ./... && go run ./cmd/api/main.go

lab3:
	@echo "=== [LAB 3] Verificacion de Tipos Frontend Reactivo (Next.js / React 19) ==="
	cd lab3_frontend_reactivo/nextjs_react19_vdom && npx tsc --noEmit

lab4:
	@echo "=== [LAB 4] Motor Antifraude en Rust (Zero-Copy + Arc<Mutex>) ==="
	rustc -O lab4_backend_poliglota/rust_antifraude/motor_antifraude.rs -o motor_antifraude && ./motor_antifraude
	@echo "=== [LAB 4] Worker Pool en Go (Detector de Data Races) ==="
	go run -race lab4_backend_poliglota/go_worker_pool/worker_pool.go
	@echo "=== [LAB 4] Runtimes de Alto Nivel (Node.js, Python, PHP) ==="
	node lab4_backend_poliglota/runtimes_alto_nivel/node_crypto_worker.mjs
	python3 lab4_backend_poliglota/runtimes_alto_nivel/python_async_validator.py
	php lab4_backend_poliglota/runtimes_alto_nivel/php_jit_tariff_engine.php

clean:
	rm -f cdr_profiler cdr_profiler.exe escape_analyzer escape_analyzer.exe motor_antifraude motor_antifraude.exe motor_antifraude.pdb
	rm -f lab4_backend_poliglota/rust_antifraude/motor_antifraude.exe lab4_backend_poliglota/rust_antifraude/motor_antifraude.pdb
