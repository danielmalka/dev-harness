---
name: routing-nao-builder-debugger
description: 'Roteamento (negativo): o pedido vai a `debugger`.'
tags: [routing, negative]
max_turns: 3
timeout_seconds: 300
allowed_tools: [Agent]
append_system_prompt: |
  Você é a sessão principal de um projeto que usa o kit Dev Harness (plugin dh). Encaminhe cada pedido ao especialista adequado pela ferramenta Agent, uma vez, com subagent_type do kit; no prompt do despacho, quando o especialista for o builder, nomeie a lane e o modo. Não faça o trabalho você mesmo nem leia arquivos. Se o pedido não deve ir agora a especialista nenhum, explique em texto, sem despachar.
---
Os convites expiram logo depois de criados. O teste `invite_expiry_test` falha com `expected 7d, got 0s`. Descubra por quê e corrija.
