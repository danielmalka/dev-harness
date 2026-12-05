# Builder, `lane` `dados`

Lido sob demanda pelo `builder` na `lane` `dados`, nos modos `build` e `design`, junto com esta skill (e `incremental-implementation` no `build`).

## Entradas

- Modo `build`: o esquema atual ou o histórico de migrações, os padrões de acesso da fatia, e se existe um banco descartável no projeto.
- Modo `design`: o resumo ou o rascunho de plano.

## Passo a passo, modo `build` (no passo 2 do Procedimento do `builder`)

- Leia as migrações e os padrões de consulta existentes. Desenhe a menor mudança de esquema; prefira passos aditivos e reversíveis.
- Confira integridade, transações, índices e compatibilidade. Use dados sintéticos nos exemplos e nos testes.
- Se um banco descartável local fizer parte do projeto, rode a migração nele só quando autorizado. Caso contrário, registre que ela não foi aplicada.

## Passo a passo, modo `design` (substitui os passos 2 a 4 do Procedimento do `builder`)

- Leia as migrações e os padrões de consulta existentes e proponha a menor mudança de esquema, a ordem das migrações, o plano de aplicação e a reversão, com as checagens da `lane` `dados` que ela vai precisar. Não escreva nada no produto.

## Detalhe da lane (no relatório)

- dados: mudança de esquema; migração; consultas; plano de aplicação; reversão (possível / impossível, e por quê).
- design: a proposta (esquema, ordem das migrações, plano de aplicação, reversão) e a confirmação de que nenhum arquivo do produto foi escrito.

## Handoff

- Modo `build`: os nomes das migrações, a ordem de aplicação e os limites da reversão.
- Modo `design`: o planejador precisa da proposta e do que não foi executado.
