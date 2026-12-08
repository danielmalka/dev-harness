# Builder, `lane` `frontend`

Lido sob demanda pelo `builder` na `lane` `frontend`, modo `build`, junto com `incremental-implementation` e esta skill. O `qa-verifier` não precisa deste arquivo.

## Entradas

- O comportamento desejado e o aceite, o contrato de API ou um stub registrado, e os padrões de UI locais.

## Passo a passo (no passo 2 do Procedimento do `builder`)

- Implemente o fluxo com os estados que o aceite nomeia. Não adicione estados decorativos.
- Cubra os caminhos de teclado que a fatia exige. Confira duas larguras quando o layout estiver no escopo.
- Se não houver navegador disponível, diga que a verificação visual está pendente. Checagem de tipos não é interação.

## Detalhe da lane (no relatório)

- frontend: fluxo entregue; estados (carregamento / erro / vazio / nenhum necessário); evidência de navegador ou pendente.

## Handoff

- O caminho de interação, as viewports afirmadas e qualquer parte visual não verificada.
