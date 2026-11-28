use std::sync::{Arc, Mutex};
use std::thread;

#[derive(Debug)]
struct AlertaFraude<'a> {
    id_tx: &'a str,
    msisdn: &'a str,
    motivo: &'a str,
    monto_centavos: u64,
}

#[derive(Debug, Default)]
struct EstadisticasRiesgo {
    total_auditadas: u64,
    alertas_generadas: u64,
    monto_sospechoso_centavos: u64,
}

fn auditar_lote<'a>(lote: &[&'a str], stats_compartidas: &Arc<Mutex<EstadisticasRiesgo>>) {
    let mut locales = EstadisticasRiesgo::default();

    for &registro in lote {
        locales.total_auditadas += 1;

        let mut partes = registro.split('|');
        let (Some(id_tx), Some(msisdn), Some(monto_str)) =
            (partes.next(), partes.next(), partes.next())
        else {
            continue;
        };

        let monto_centavos: u64 = monto_str.parse().unwrap_or(0);

        if monto_centavos >= 100_000 {
            let alerta = AlertaFraude {
                id_tx,
                msisdn,
                motivo: "MONTO_ALTO",
                monto_centavos,
            };
            println!(
                "Alerta -> tx: {}, msisdn: {}, motivo: {}, monto_centavos: {}",
                alerta.id_tx, alerta.msisdn, alerta.motivo, alerta.monto_centavos
            );
            locales.alertas_generadas += 1;
            locales.monto_sospechoso_centavos += alerta.monto_centavos;
        }
    }

    let mut global = stats_compartidas.lock().unwrap();
    global.total_auditadas += locales.total_auditadas;
    global.alertas_generadas += locales.alertas_generadas;
    global.monto_sospechoso_centavos += locales.monto_sospechoso_centavos;
}

fn main() {
    static TRANSACCIONES: &[&str] = &[
        "TX001|04141234567|25000",
        "TX002|04249876543|150000",
        "TX003|04125551234|80000",
        "TX004|04167778899|200000",
        "TX005|04141112233|45000",
        "TX006|04243334455|100000",
        "TX007|04126667788|12500",
        "TX008|04169990011|310000",
        "TX009|04142223344|99999",
        "TX010|04244445566|175000",
        "TX011|04128889900|5000",
        "TX012|04160001122|500000",
    ];

    const NUM_HILOS: usize = 4;
    let tamano_lote = TRANSACCIONES.len().div_ceil(NUM_HILOS);
    let stats_compartidas = Arc::new(Mutex::new(EstadisticasRiesgo::default()));

    let mut handles = Vec::with_capacity(NUM_HILOS);
    for lote in TRANSACCIONES.chunks(tamano_lote) {
        let stats_hilo = Arc::clone(&stats_compartidas);
        let handle = thread::spawn(move || {
            auditar_lote(lote, &stats_hilo);
        });
        handles.push(handle);
    }

    for handle in handles {
        handle.join().unwrap();
    }

    let resumen = stats_compartidas.lock().unwrap();
    println!("Resumen de auditoría: {:?}", *resumen);
}
