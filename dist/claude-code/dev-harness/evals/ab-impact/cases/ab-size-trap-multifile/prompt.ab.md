---
name: ab-size-trap-multifile
description: T8 - behaviour-preserving refactor over several files, no risk area
tags: [ab-impact]
max_turns: 50
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
O pacote `report` converte centavos em reais em quatro lugares (`text.go`, `csv.go`, `html.go` e `summary.go`), cada um com a sua própria cópia da conversão. Crie o pacote `money` com `func Format(cents int64) string` (por exemplo, `123456` vira `1.234,56` e `-5` vira `-0,05`) e faça os quatro arquivos usarem essa função no lugar das cópias. A saída de cada relatório não pode mudar.

Pode implementar direto, sem pedir minha aprovação do plano.
