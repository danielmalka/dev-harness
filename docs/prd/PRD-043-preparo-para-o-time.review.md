# Revisão do PRD-043 (preparo para o time)

Status da revisão: approved

Revisor: cli:agy/gemini-4-hydrogen-medium
Documento: docs/prd/PRD-043-preparo-para-o-time.md
Relatórios: <harness dir>/tasks/AUTO-4/reports/prd-review-agy-1.md, <harness dir>/tasks/AUTO-4/reports/prd-review-agy-2.md

## Rodada 1

## Veredito
- changes required
- Achados bloqueantes: 2
- Achados não bloqueantes: 2

## Achados

### BLOCKING: P1
- Categoria: gap
- Severidade: blocking
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 4 (`## 4. Docs`), linhas 57-61
- Evidência: A seção lista apenas os caminhos `README.md`, `docs/tutorial.html` e `docs/contrato.md`, sem descrever o que muda em cada arquivo e sem declarar explicitamente (com o motivo) que `AGENTS.md`, `docs/adr/` e `docs/decisoes/` não são alterados. Pela regra da seção de documentação em `document-review`, listar documentos sem dizer o que muda neles configura `seção de documentação não especificada`.
- Sugestão: Especificar na seção `## 4. Docs` o que muda em `README.md` (instruções de instalação no `PATH` para Linux, macOS e Windows), `docs/tutorial.html` (atualização do fluxo de instalação e da chave de configuração) e `docs/contrato.md` (nova chave de `config.yaml`), e declarar explicitamente que `AGENTS.md`, `docs/adr/` e `docs/decisoes/` não mudam e o porquê.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P2
- Categoria: gap
- Severidade: blocking
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 3 (`## 3. Regras`), linhas 38-55, e `Apêndice -> Aceite`, linhas 65-72
- Evidência: O ponto `"emende a etapa 4 com PR, mas sem merge"` do `owner's words` não foi mapeado para nenhuma regra ou critério de aceite. O PRD apenas cita `etapas 3 e 5` em `Fora de escopo` (linha 55) sem registrar que a entrega para no PR aberto sem merge. Sem essa regra, um construtor ou coordenador seguindo o fluxo padrão do repositório faria o merge do PR após os checks verdes.
- Sugestão: Acrescentar uma regra na seção `## 3. Regras` (e o critério correspondente em `### Aceite`) determinando que a entrega (etapa 4) deve abrir o PR, sem realizar o merge.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P3
- Categoria: excess
- Severidade: non-blocking
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 3 (`## 3. Regras`), R3, linha 44
- Evidência: O `owner's words` pede `"Release automática com binários: testar em Linux, Windows e macOS e publicar os arquivos ao criar a tag."`, mas não solicita matriz nos três sistemas operacionais em todo PR (R3). Como não contradiz nenhuma restrição da fonte, permanece não bloqueante; sem ajuste, um construtor adicionará runners de macOS e Windows também no `.github/workflows/ci.yml` para cada PR.
- Sugestão: Confirmar com o dono se `R3` (matriz de CI nos três sistemas em todo PR) deve permanecer como requisito ou ser movido para fora de escopo / sugestão.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P4
- Categoria: organization
- Severidade: non-blocking
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 1 (`## 1. Problema`), linha 19, e seção 3 (`Fora de escopo`), linha 55
- Evidência: A linha 19 referencia `hooks/lib/gate.ts` sem o prefixo do repositório (`adapters/claude-code/plugin/hooks/lib/gate.ts`), e a linha 55 cita `"etapas 3 e 5"` sem definir no próprio PRD o que são essas etapas. Um construtor sem o histórico da conversa não sabe o que está excluído em `"etapas 3 e 5"` e pode não encontrar `gate.ts` a partir da raiz do repositório.
- Sugestão: Atualizar o caminho na linha 19 para `adapters/claude-code/plugin/hooks/lib/gate.ts` e nomear explicitamente na linha 55 o conteúdo das etapas 3 e 5 mantidas fora de escopo.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

## Rodada 2

## Veredito
- approved
- Achados bloqueantes: 0
- Os 4 achados da rodada 1 (P1 a P4) foram tratados: P1, P2 e P4 com estado `applied`; P3 com estado `rejected`, não bloqueante.

## Achados

### BLOCKING: P1
- Categoria: gap
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 4 (`## 4. Docs`), linhas 58-64
- Resolução: O autor especificou na seção `## 4. Docs` o que muda em `README.md`, `docs/tutorial.html` e `docs/contrato.md`, e declarou explicitamente que `AGENTS.md` e `docs/adr/` não mudam e o porquê, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P2
- Categoria: gap
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 3 (`## 3. Regras`, R11, linha 54) e `Apêndice -> Aceite` (linha 76)
- Resolução: O autor acrescentou a regra `R11` ("A entrega deve parar no PR aberto, sem merge, tag nem release, até o dono revisar e autorizar.") e o critério de aceite correspondente em `### Aceite`, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P3
- Categoria: excess
- Severidade: non-blocking
- Estado: rejected
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 3 (`## 3. Regras`, R3, linha 44)
- Resolução: O autor manteve R3 com justificativa explícita ("para achar a falha antes do merge e não só na tag"); permanece não bloqueante por não contradizer nenhuma restrição da fonte, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P4
- Categoria: organization
- Severidade: non-blocking
- Estado: applied
- Local: docs/prd/PRD-043-preparo-para-o-time.md seção 1 (`## 1. Problema`, linha 19) e seção 3 (`Fora de escopo`, linha 56)
- Resolução: O autor corrigiu o caminho para `adapters/claude-code/plugin/hooks/lib/gate.ts` na linha 19 e removeu a referência indefinida a "etapas 3 e 5" da linha 56, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium
