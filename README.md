# ARA 1252 — Pricing Dashboard

**English** · [Português](README.pt-BR.md) · [Español](README.es.md) — [README.md](README.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo">

> A lime target panel with price speedometers: current prices against goals, revenue now versus revenue at target, and how many items already hit their mark — local and private.

Local, private, trilingual (EN/PT/ES) — part of the ARA 12xx family (Work, Business & Production).

## What it does

For each item (current price, target price, units) it computes attainment %, current revenue, target revenue and the gap; the summary totals revenue, target revenue, overall attainment and counts of items on/above and below target.

## Demo (deterministic, offline)

```bash
./bin/ara1252 demo
```

```json
{
  "summary": {
    "revenue": 24711.5,
    "targetRevenue": 26635.5,
    "attainmentPct": 92.78,
    "onTarget": 2,
    "belowTarget": 2
  },
  "items": [
    {
      "name": "Coffee 500g",
      "current": 24.9,
      "target": 27.9,
      "attainmentPct": 89.25,
      "revenue": 10209,
      "targetRevenue": 11439,
      "gap": 1230,
      "status": "below"
    },
    {
      "name": "Olive oil",
      "current": 39.9,
      "target": 39.9,
      "attainmentPct": 100,
      "revenue": 7182,
      "targetRevenue": 7182,
      "gap": 0,
      "status": "on-target"
    },
    {
      "name": "Granola",
      "current": 16.5,
      "target": 19.9,
      "attainmentPct": 82.91,
      "revenue": 4290,
      "targetRevenue": 5174,
      "gap": 884,
      "status": "below"
    },
    {
      "name": "Honey 350g",
      "current": 31.9,
      "target": 29.9,
      "attainmentPct": 106.69,
      "revenue": 3030.5,
      "targetRevenue": 2840.5,
      "gap": -190,
      "status": "on-target"
    }
  ]
}
```

Example input: [`exemplo/dados.json`](exemplo/dados.json)

```bash
./bin/ara1252 panel exemplo/dados.json
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run

```bash
./bin/ara1252 serve   # http://127.0.0.1:12520
```

Then open the page: English by default, EN/PT/ES selector in the corner, preference saved in your browser (localStorage).

## API

JSON API on the same local server:

- `GET /api/health` → `{"ok":true,"agente":"ara1252","porta":12520}`
- `GET /api/demo`
- `POST /api/panel`

## Tests

```bash
make check
```

## Privacy

Runs only on `127.0.0.1`, standard library only, zero dependencies, no cloud, no telemetry, no external network. Your numbers never leave your machine.

## Honest limits

Honest limits: a local pricing organizer based on numbers you provide. It does not replace a pricing/finance professional, market research or official tax guidance.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
