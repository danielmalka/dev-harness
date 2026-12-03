# ADR-013 · Preparo do projeto com mapa de verificação derivado e prova de comandos com consentimento

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-03 |
| Decisor | Daniel Malka (cartão 314) |
| Origem | PRD-032, adendo de 2026-12-03; avaliação do cartão 314 |
| Reversibilidade | barata e local |

## 1. Contexto

- Pergunta: o `/dh:setup` deve continuar só registrando o perfil, ou também produzir uma forma de provar o comportamento e medir o que falta para um agente entregar com segurança?
- Forças: o setup não pode executar comandos que leu do repositório (`project-onboarding`, passo 6); o `REVIEW.md` é lido da branch base e qualquer edição nele para o merge; o `FACTS.md` já é o dono das armadilhas com `caminho:linha`; o `MEMORY.md` tem teto de 1.200 caracteres por entrada e 40.000 bytes por arquivo; o cartão 313 estuda reduzir o kit, então a solução não deve criar comando, skill ou template.
- O que falta hoje: um mapa de verificação por funcionalidade, um registro curto das lacunas de prontidão e uma prova de que os comandos descobertos realmente rodam.

## 2. Opções consideradas

| Dimensão | A · §7 no `REPO-MAP` + `MEMORY` curto | B · `PREPARAR.md` próprio | C · manter como está |
|---|---|---|---|
| Complexidade | baixa: uma seção derivada e uma regra de despacho | média: um registro novo, template e ciclo de vida | nula |
| Custo de construir | pequeno | pequeno a médio | nulo |
| Custo de operar | o mapa é regenerado no bootstrap | exige curadoria manual por funcionalidade | nenhum |
| Impacto em dados | nenhum arquivo novo | um arquivo novo no harness dir | nenhum |
| Impacto em segurança | execução só pelo `qa-verifier`, com consentimento | o mesmo | nenhum |
| Familiaridade do time | alta: usa `REPO-MAP`, `MEMORY`, `FACTS` e `qa-verifier` | média: mais um registro para manter | alta |

## 3. Decisão

- Escolhida: A.
- Motivo decisivo: reaproveita os registros e o papel que já existem, sem aumentar comando, skill ou template, e mantém o `REVIEW.md` fora do caminho.
- Descartadas: B porque cria mais um registro e um template, contra a direção do cartão 313; C porque deixa o setup sem mapa de verificação e sem prova dos comandos.
- Preferência declarada: nenhuma.

## 4. Consequências

- Fica mais fácil: o agente chega à funcionalidade pelo §7 e o `/dh:verify` tem uma dica de fluxo; o dono vê o que falta para provar que terminou.
- Fica mais difícil: o §7 é derivado e regenerado, então edição manual nele se perde no próximo bootstrap; o detalhe das lacunas fica no `MEMORY.md`, não no mapa.
- Dívida assumida: a prova dos comandos depende do consentimento do dono e de um `qa-verifier` disponível; sem isso, o registro é `not-run`.
- Contratos afetados: `REPO-MAP.md` (240 linhas, §7 até 40), `MEMORY.md` (entrada curta por lacuna), `AGENTS.md` do projeto (linha `Como provar cada parte:`), `coordinator`, `/dh:verify`, `qa-verifier`.

## 5. Validação

- Check que prova que funciona: `internal/kit/preparar_contract_test.go`, `go test ./...`, `go vet ./...`, `dh validate .`, `go run ./cmd/dh build` e prova de clone limpo.
- Sinal de que está falhando: o §7 é gerado e o `qa-verifier` não recebe o mapa; o `MEMORY.md` passa de 1.200 caracteres em uma entrada de preparo; o setup executa comando sem o sim do dono; o `REVIEW.md` é alterado para hospedar o mapa.

## 6. Revisar quando

- O cartão 313 decidir remover o `REPO-MAP` ou o `qa-verifier` do fluxo.
- O primeiro uso real mostrar que o §7 derivado fica defasado entre bootstraps.
- O custo de rodar test/lint/build no setup passar do teto de 10 minutos com frequência.
