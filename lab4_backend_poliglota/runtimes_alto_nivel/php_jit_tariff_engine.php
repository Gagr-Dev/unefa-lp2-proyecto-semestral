<?php

declare(strict_types=1);

enum TipoRed: string
{
    case INTERNA = 'interna';
    case NACIONAL = 'nacional';
    case INTERNACIONAL = 'internacional';
    case CRIPTO = 'cripto';
}

readonly class CalculoTarifa
{
    public function __construct(
        public TipoRed $red,
        public float $montoBase,
        public float $comision,
        public float $total,
    ) {}
}

readonly class MotorTarifas
{
    public function __construct(
        private float $tarifaFijaInternacional = 5.00,
    ) {}

    public function calcular(TipoRed $red, float $monto): CalculoTarifa
    {
        if ($monto <= 0.0) {
            throw new InvalidArgumentException('El monto debe ser mayor que cero.');
        }

        $comision = match ($red) {
            TipoRed::INTERNA => 0.0,
            TipoRed::NACIONAL => $monto * 0.015,
            TipoRed::INTERNACIONAL => ($monto * 0.035) + $this->tarifaFijaInternacional,
            TipoRed::CRIPTO => $monto * 0.01,
        };

        $comisionRedondeada = round($comision, 2);
        $total = round($monto + $comisionRedondeada, 2);

        return new CalculoTarifa(
            red: $red,
            montoBase: $monto,
            comision: $comisionRedondeada,
            total: $total,
        );
    }
}

$motor = new MotorTarifas();

$operaciones = [
    [TipoRed::INTERNA, 500.00],
    [TipoRed::NACIONAL, 1200.00],
    [TipoRed::INTERNACIONAL, 800.00],
    [TipoRed::CRIPTO, 350.00],
];

echo "Motor de Tarifas (PHP " . PHP_VERSION . ")\n";
foreach ($operaciones as [$red, $monto]) {
    $resultado = $motor->calcular($red, $monto);
    printf(
        "- Red: %-13s | Base: %8.2f | Comisión: %6.2f | Total: %8.2f\n",
        $resultado->red->value,
        $resultado->montoBase,
        $resultado->comision,
        $resultado->total,
    );
}
