# ARA 1552 · Public Budget Watch

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1552 logo" width="96">

> Previsto versus executado, área por área.

## O que faz

Explora a execução do orçamento público área por área: previsto x executado, % de execução, alertas de sub/sobre-execução, totais e áreas extremas.

- **UI:** budget pie columns — dark premium dashboard, accent `#60a5fa`, trilingual EN/PT/ES with selector and saved preference (English by default).
- **Stack:** Go, standard library only, zero dependencies, local/private on `127.0.0.1:15520`.

## Demonstração (offline, dados fictícios, data de referência 2026-12-18)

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

## Captura de tela

![print](assets/print.png)

## Gráfico gerado pela própria ferramenta

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1552 demo                        # offline demo
./bin/ara1552 watch exemplo/budget.json   # Entrada de exemplo
./bin/ara1552 grafico assets/grafico.svg  # regenerate chart
./bin/ara1552 serve                       # http://127.0.0.1:15520
./bin/ara1552 --version
make check                               # tests + chart diff + demo + example
```

## API (só local)

- `GET /api/health` → `{"ok":true,"agente":"ara1552","porta":15520}`
- `GET /api/demo` → demo report as JSON
- `POST /api/watch` → JSON payload in, JSON report out (see `exemplo/budget.json`)

## Testes

`make test` / `make check` — core logic, deterministic chart, trilingual page (same i18n keys in EN/PT/ES, selector, localStorage) and the three READMEs. CI on ubuntu-24.04 runs tests + demo + example + chart diff.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, só biblioteca padrão, zero dependências, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Apenas auxílio educacional de planejamento — **não é aconselhamento jurídico** nem fonte oficial. Regras eleitorais, de financiamento de campanha, orçamento, acesso à informação e processo legislativo variam por jurisdição e mudam; tetos, prazos e formulários devem ser confirmados no órgão eleitoral/tribunal/autoridade pública oficial ou com advogado qualificado. Ele raciocina só sobre os dados que você digita; não busca nada e não prova nada sobre o mundo real.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
