# MEMORY

Memória operacional deste projeto. Escrita exclusiva do Coordenador.

## Regras de uso

- O Coordenador consulta este arquivo no início de cada execução, na retomada e antes de delegar; mantém o estado atualizado após resultados relevantes.
- Subagentes recebem o contexto necessário no despacho e devolvem evidências, decisões pendentes e riscos ao Coordenador. Não editam este arquivo, EPOCHAL.md ou RISKS.md.
- Registrar fatos de execução com data/hora e fuso em ISO 8601, referências relativas ao projeto e distinção entre confirmado, hipótese e pendente. Não registrar segredos.
- Manter objetivo, escopo autorizado, decisões vigentes, bloqueios, responsáveis, evidências e próximo passo. Histórico recente deve ser breve.
- Por despacho, registrar papel, modelo padrão, modelo solicitado, motivo da troca e modelo efetivo quando observável; caso contrário, registrar não verificado. Respeitar orçamento e disponibilidade autorizados.
- Consolidar pelo procedimento consolidate-memory: preservar primeiro uma cópia integral em EPOCHAL.md, conferir a gravação e só então enxugar este arquivo. Nunca descartar estado ainda necessário à execução.
- Orçamento: cada entrada nova ou alterada (um item, ou um parágrafo sob um título) tem no máximo 1200 caracteres, e o arquivo tem no máximo 40000 bytes. O detalhe vai para um arquivo da pasta da tarefa; a entrada guarda o caminho e uma frase. Entradas existentes ficam como estão.
- No preparo do `/dh:setup`, cada lacuna aberta do §7 do `REPO-MAP.md` vira uma entrada curta em `## Pendências, bloqueios e próximo passo`, uma por lacuna e no máximo 1.200 caracteres; não copie a tabela de 10 itens nem o §7 inteiro.
- Não carregar EPOCHAL.md ou RISKS.md automaticamente junto desta memória. Histórico exige necessidade concreta ou pedido explícito; incidentes exigem avaliação do risco da mudança.
- Apenas uma sessão de Coordenador pode escrever os registros do projeto por vez. Esta regra de coordenação não constitui bloqueio técnico de arquivos.

## Execução vigente

Nenhuma execução registrada.

<!-- Ao iniciar: ID da tarefa, início com fuso, objetivo, escopo autorizado, status,
responsáveis, arquivos afetados e referências ao plano ou artefatos da tarefa. -->

## Decisões e restrições vigentes

Nenhuma decisão registrada.

<!-- Por decisão: data/hora, decisão, motivo, fonte e condição de revisão. -->

## Pendências, bloqueios e próximo passo

Nenhuma pendência registrada.

<!-- Por item: ID da tarefa, responsável, dependência, condição de conclusão e
próxima ação concreta. Incidente grave ainda aberto deve permanecer visível aqui.
Preparo para agentes: uma entrada curta por lacuna aberta do §7 do REPO-MAP, no
máximo 1.200 caracteres cada; não copie a tabela de 10 itens. -->

## Evidências recentes

Nenhuma evidência registrada.

<!-- Por evidência: data/hora, tarefa, verificação realizada, resultado e caminho
relativo do artefato. Separar passou, falhou e não executado. -->

## Histórico breve

Nenhum evento registrado.

<!-- Por evento: data/hora, tarefa, fato ou resultado e referência relevante.
O Coordenador preserva o texto integral no arquivo histórico antes de removê-lo daqui. -->

## Última consolidação

Nenhuma consolidação realizada.

<!-- Registrar ID do lote, data/hora e referência à seção correspondente em EPOCHAL.md. -->
