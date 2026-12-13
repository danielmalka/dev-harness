---
name: ab-simple-slug-hyphen
description: T7 - small local bug in one Go function, one file
tags: [ab-impact]
max_turns: 40
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
O `slug.Make` sobra um hífen quando o título começa ou termina com pontuação ou espaço: `slug.Make("Fim de Ano!")` devolve `fim-de-ano-`, e o certo é `fim-de-ano`. O mesmo vale no começo do título. Corrija.

Pode implementar direto, sem pedir minha aprovação do plano.
