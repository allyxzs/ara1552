# ARA 1552 · Public Budget Watch

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1552 logo" width="96">

> Previsto frente a ejecutado, área por área.

## Qué hace

Explora la ejecución del presupuesto público área por área: previsto frente a ejecutado, % de ejecución, alertas de sub/sobre-ejecución, totales y áreas extremas.

- **UI:** budget pie columns — dark premium dashboard, accent `#60a5fa`, trilingual EN/PT/ES with selector and saved preference (English by default).
- **Stack:** Go, standard library only, zero dependencies, local/private on `127.0.0.1:15520`.

## Demostración (sin conexión, datos ficticios, fecha de referencia 2026-12-18)

```bash
./bin/ara1552 demo
```

```json
{
  "agent": "ara1552",
  "year": 2026,
  "areas": 6,
  "total_planned": 3870000,
  "total_executed": 3449700,
  "execution_pct": 89.1,
  "flagged_areas": 2,
  "lowest_execution_area": "Transport",
  "highest_execution_area": "Culture",
  "by_area": [
    {
      "area": "Health",
      "planned": 1200000,
      "executed": 1140000,
      "execution_pct": 95,
      "flag": "on_track"
    },
    {
      "area": "Education",
      "planned": 950000,
      "executed": 902500,
      "execution_pct": 95,
      "flag": "on_track"
    },
    {
      "area": "Transport",
      "planned": 600000,
      "executed": 318000,
      "execution_pct": 53,
      "flag": "under_executed"
    },
    {
      "area": "Culture",
      "planned": 180000,
      "executed": 196200,
      "execution_pct": 109,
      "flag": "over_executed"
    },
    {
      "area": "Environment",
      "planned": 240000,
      "executed": 228000,
      "execution_pct": 95,
      "flag": "on_track"
    },
    {
      "area": "Security",
      "planned": 700000,
      "executed": 665000,
      "execution_pct": 95,
      "flag": "on_track"
    }
  ],
  "disclaimer": "Educational explorer over supplied data; not legal advice. Confirm in official budget records."
}
```

## Captura de pantalla

![print](assets/print.png)

## Gráfico generado por la propia herramienta

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1552 demo                        # offline demo
./bin/ara1552 watch exemplo/budget.json   # Entrada de ejemplo
./bin/ara1552 grafico assets/grafico.svg  # regenerate chart
./bin/ara1552 serve                       # http://127.0.0.1:15520
./bin/ara1552 --version
make check                               # tests + chart diff + demo + example
```

## API (solo local)

- `GET /api/health` → `{"ok":true,"agente":"ara1552","porta":15520}`
- `GET /api/demo` → demo report as JSON
- `POST /api/watch` → JSON payload in, JSON report out (see `exemplo/budget.json`)

## Pruebas

`make test` / `make check` — core logic, deterministic chart, trilingual page (same i18n keys in EN/PT/ES, selector, localStorage) and the three READMEs. CI on ubuntu-24.04 runs tests + demo + example + chart diff.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1`, solo biblioteca estándar, cero dependencias, sin red externa, sin CDN, sin telemetría. Sus datos nunca salen de su máquina.

## Límites honestos

Solo ayuda educativa de planificación — **no es asesoramiento legal** ni fuente oficial. Las normas electorales, de financiación de campañas, presupuesto, acceso a la información y proceso legislativo varían por jurisdicción y cambian; topes, plazos y formularios deben verificarse en la autoridad electoral/judicial/pública oficial o con un abogado cualificado. Razona solo sobre los datos que usted escribe; no busca nada ni prueba nada sobre el mundo real.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
