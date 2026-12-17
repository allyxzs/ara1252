# ARA 1252 — Panel de Precios

**English** · [Português](README.pt-BR.md) · [Español](README.es.md) — [README.md](README.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo">

> Un panel de metas lima con velocímetros de precio: precios actuales contra las metas, ingresos de hoy contra los ingresos en la meta y cuántos artículos ya alcanzaron el objetivo — local y privado.

Local, privado y trilingüe (EN/PT/ES) — parte de la familia ARA 12xx (Trabajo, Negocios y Producción).

## Qué hace

Para cada artículo (precio actual, precio meta, unidades) calcula cumplimiento %, ingresos actuales, ingresos en la meta y la brecha; el resumen suma ingresos, ingresos meta, cumplimiento general y cuántos artículos están en/sobre y bajo la meta.

## Demo (determinista, sin conexión)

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

Entrada de ejemplo: [`exemplo/dados.json`](exemplo/dados.json)

```bash
./bin/ara1252 panel exemplo/dados.json
```

## Captura

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

```bash
./bin/ara1252 serve   # http://127.0.0.1:12520
```

Luego abre la página: inglés por defecto, selector EN/PT/ES en la esquina y preferencia guardada en el navegador (localStorage).

## API

API JSON en el mismo servidor local:

- `GET /api/health` → `{"ok":true,"agente":"ara1252","porta":12520}`
- `GET /api/demo`
- `POST /api/panel`

## Pruebas

```bash
make check
```

## Privacidad

Funciona solo en `127.0.0.1`, solo biblioteca estándar, cero dependencias, sin nube, sin telemetría, sin red externa. Tus números nunca salen de tu máquina.

## Límites honestos

Límites honestos: organizador local de precios a partir de los números que aportas. No sustituye a un profesional de precios/finanzas, investigación de mercado ni orientación tributaria oficial.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
