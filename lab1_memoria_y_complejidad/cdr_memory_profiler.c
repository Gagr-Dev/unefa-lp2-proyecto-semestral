#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <stddef.h>

static uint64_t variable_global = 5;

struct CDR_Desalineado {
	char		tipo_red;			//1 byte + 7 bytes
	uint64_t	imsi_abonado;		//8 bytes
	char 		bandera_roaming;	//1 byte + 4 bytes
	uint32_t 	celda_id;			//4 bytes
	char 		codigo_estado;		//1 byte + 3 bytes
	uint16_t 	puerto_origen;		//2 bytes + 2 bytes
};

struct CDR_Optimizado {
	uint64_t	imsi_abonado;		//8 bytes
	uint32_t 	celda_id;			//4 bytes
	uint16_t 	puerto_origen;		//2 bytes
	char		tipo_red;			//1 byte
	char 		bandera_roaming;	//1 byte
	char 		codigo_estado;		//1 byte
};


int main(void) {
       uint64_t variable_local = 123456789ULL;
       
       struct CDR_Optimizado *registro_heap =
        (struct CDR_Optimizado *)malloc(sizeof(struct CDR_Optimizado));
    if (registro_heap == NULL) {
        perror("Error al asignar memoria en el Heap");
        return EXIT_FAILURE;
    }
    registro_heap->imsi_abonado = 734010000000001ULL;
    registro_heap->celda_id = 4096U;
    registro_heap->puerto_origen = 2152U;
    registro_heap->tipo_red = '5';
    registro_heap->bandera_roaming = 0;
    registro_heap->codigo_estado = 1;
 
    printf("Global (.data): %p\n", (void *)&variable_global);
    printf("Local (Stack):  %p\n", (void *)&variable_local);
    printf("Dinamico (Heap):%p\n\n", (void *)registro_heap);

	printf("=== TAMANO Y DESPLAZAMIENTOS ===\n");
    printf("sizeof(struct CDR_Desalineado) = %zu bytes\n",
           sizeof(struct CDR_Desalineado));
    printf("  offset tipo_red:          %zu\n",
           offsetof(struct CDR_Desalineado, tipo_red));
    printf("  offset imsi_abonado:      %zu\n",
           offsetof(struct CDR_Desalineado, imsi_abonado));
    printf("  offset bandera_roaming:   %zu\n",
           offsetof(struct CDR_Desalineado, bandera_roaming));
    printf("  offset celda_id:          %zu\n",
           offsetof(struct CDR_Desalineado, celda_id));
    printf("  offset codigo_estado:     %zu\n",
           offsetof(struct CDR_Desalineado, codigo_estado));
    printf("  offset puerto_origen:     %zu\n\n",
           offsetof(struct CDR_Desalineado, puerto_origen));

    printf("sizeof(struct CDR_Optimizado)  = %zu bytes\n",
           sizeof(struct CDR_Optimizado));
    printf("  offset imsi_abonado:      %zu\n",
           offsetof(struct CDR_Optimizado, imsi_abonado));
    printf("  offset celda_id:          %zu\n",
           offsetof(struct CDR_Optimizado, celda_id));
    printf("  offset puerto_origen:     %zu\n",
           offsetof(struct CDR_Optimizado, puerto_origen));
    printf("  offset tipo_red:          %zu\n",
           offsetof(struct CDR_Optimizado, tipo_red));
    printf("  offset bandera_roaming:   %zu\n",
           offsetof(struct CDR_Optimizado, bandera_roaming));
    printf("  offset codigo_estado:     %zu\n\n",
           offsetof(struct CDR_Optimizado, codigo_estado));

    size_t ahorro_por_registro = sizeof(struct CDR_Desalineado) - sizeof(struct CDR_Optimizado);
    double ahorro_millones_bytes = (10000000.0 * (double)ahorro_por_registro) / 1000000.0;
    size_t por_linea_l1_desalineado = 64 / sizeof(struct CDR_Desalineado);
    size_t por_linea_l1_optimizado = 64 / sizeof(struct CDR_Optimizado);

    printf("=== IMPACTO EN RAM Y CACHE L1 (64B) ===\n");
    printf("Ahorro para 10.000.000 de CDRs: %.2f millones de bytes (%.2f MB)\n",
           ahorro_millones_bytes,
           (10000000.0 * (double)ahorro_por_registro) / (1024.0 * 1024.0));
    printf("Registros por linea L1 (64B) - Desalineado: %zu | Optimizado: %zu (48B usados, 16B libres)\n\n",
           por_linea_l1_desalineado, por_linea_l1_optimizado);

	free(registro_heap);	
	return 0;
}
