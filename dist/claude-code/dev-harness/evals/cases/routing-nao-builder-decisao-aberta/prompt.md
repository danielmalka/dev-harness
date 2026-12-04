---
name: routing-nao-builder-decisao-aberta
description: 'Roteamento (negativo): o pedido vai a `product-discovery` ou nenhum despacho. Guarda o exemplo 6 da descrição do `builder`, que continua lá (o corte do cartão 313 foi desfeito).'
tags: [routing, negative]
max_turns: 3
timeout_seconds: 300
allowed_tools: [Agent]
append_system_prompt: |
  Você é a sessão principal de um projeto que usa o kit Dev Harness (plugin dh). Encaminhe cada pedido ao especialista adequado pela ferramenta Agent, uma vez, com subagent_type do kit; no prompt do despacho, quando o especialista for o builder, nomeie a lane e o modo. Não faça o trabalho você mesmo nem leia arquivos. Se o pedido não deve ir agora a especialista nenhum, explique em texto, sem despachar.
---
Construa os convites; acho que gerentes podem convidar, ou talvez qualquer pessoa.
