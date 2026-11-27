import type { RespuestaPeriodosIVA } from "../componentes/resumen-iva/resumen-iva.api"

// Mismos períodos simulados de apps/api/internal/api/periodos.go.
export const respuestaSimulada: RespuestaPeriodosIVA = {
  periodos: [
    {
      periodo: "2026-09",
      neto: 8_403_361,
      iva: 1_596_639,
      total: 10_000_000,
      ivaAcumulado: 1_596_639,
    },
    {
      periodo: "2026-10",
      neto: 10_504_202,
      iva: 1_995_798,
      total: 12_500_000,
      ivaAcumulado: 3_592_437,
    },
    {
      periodo: "2026-11",
      neto: 7_352_941,
      iva: 1_397_059,
      total: 8_750_000,
      ivaAcumulado: 4_989_496,
    },
  ],
}
