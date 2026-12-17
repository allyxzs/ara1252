# ARA 1252 — Painel de Preços

**English** · [Português](README.pt-BR.md) · [Español](README.es.md) — [README.md](README.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo">

> Um painel de metas lima com velocímetros de preço: preços atuais contra as metas, receita de hoje contra a receita na meta e quantos itens já bateram o alvo — local e privado.

Local, privado e trilíngue (EN/PT/ES) — parte da família ARA 12xx (Trabalho, Negócios & Produção).

## O que faz

Para cada item (preço atual, preço-meta, unidades) calcula atingimento %, receita atual, receita na meta e a diferença; o resumo soma receita, receita-meta, atingimento geral e quantos itens estão na/acima e abaixo da meta.

## Demo (determinística, offline)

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

Entrada de exemplo: [`exemplo/dados.json`](exemplo/dados.json)

```bash
./bin/ara1252 panel exemplo/dados.json
```

## Print da tela

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1252 serve   # http://127.0.0.1:12520
```

Depois abra a página: inglês por padrão, seletor EN/PT/ES no canto e preferência salva no navegador (localStorage).

## API

API JSON no mesmo servidor local:

- `GET /api/health` → `{"ok":true,"agente":"ara1252","porta":12520}`
- `GET /api/demo`
- `POST /api/panel`

## Testes

```bash
make check
```

## Privacidade

Roda só em `127.0.0.1`, só biblioteca padrão, zero dependências, sem nuvem, sem telemetria, sem rede externa. Seus números nunca saem da sua máquina.

## Limites honestos

Limites honestos: organizador local de preços a partir dos números que você fornece. Não substitui profissional de precificação/finanças, pesquisa de mercado nem orientação tributária oficial.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
