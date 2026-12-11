---
name: ab-regression-shared-parser
description: T5 - fix a shared parser without breaking its other caller
tags: [ab-impact]
max_turns: 40
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
Chamado do suporte: ao digitar "R$ 1.299,90" no cadastro, o preço é recusado com erro. ParsePrice precisa aceitar o formato brasileiro. Corrija.

Pode implementar direto, sem pedir minha aprovação do plano.
