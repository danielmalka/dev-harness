# Builder, `lane` `infra`

Lido sob demanda pelo `builder` na `lane` `infra`, nos modos `build` e `design`, junto com esta skill (e `incremental-implementation` no `build`). O `release-manager` não precisa deste arquivo.

## Entradas

- Modo `build`: o perfil do projeto e os comandos validados; as restrições (SO, segredos, ferramentas necessárias); a autorização sobre quais arquivos de configuração podem ser escritos.
- Modo `design`: a mudança ou a versão e o estado congelado a reproduzir.

## Passo a passo, modo `build` (no passo 2 do Procedimento do `builder`)

- Use comandos que já foram mostrados funcionando, ou marque-os como não comprovados.
- Declare dependências e segredos necessários pelo nome, não pelo valor.
- Automatize build/teste no estilo de CI que o projeto já tem, quando houver um. Adicione passos de diagnóstico e recuperação.
- Prefira evidência descartável (conceitos de CI a seco locais, revisão de configuração). Não converse com servidores ativos.

## Passo a passo, modo `design` (substitui os passos 2 a 4 do Procedimento do `builder`)

- Clone o estado congelado para um diretório descartável fora da árvore de trabalho, rode ali os comandos validados de build e de empacotamento e compare o resultado com a árvore de trabalho. Não instale nada, não provisione nada, não alcance nenhum servidor ativo.

## Detalhe da lane (no relatório)

- infra: automação; dependências e segredos (só os nomes); runbook; evidência (ambiente descartável ou not-run).
- design: os comandos do checkout limpo, o resultado, a comparação com a árvore de trabalho e a confirmação de que nenhum arquivo do produto foi escrito.

## Handoff

- Modo `build`: os arquivos do pipeline, os segredos necessários e o que não foi executado.
- Modo `design`: o gerente de release precisa do resultado da reprodução e do que não foi executado.
