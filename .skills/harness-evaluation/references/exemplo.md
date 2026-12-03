# Avaliação do harness: exemplo

(origem: movido do `SKILL.md`, cartão 313, corte 7, 2026-12-03, decisão do dono)

Gatilho estreitado em um papel de mapeamento, três rodadas por caso.

```
Condições: ativo v0.2 -> v0.3, rodadas por caso 3.

| Caso | Dimensão   | Critério                                      | Antes | Depois |
| r-01 | roteamento | carrega diante de um pedido amplo, sem escopo |  3/3  |  3/3   |
| r-02 | roteamento | NÃO carrega quando um arquivo é nomeado       |  0/3  |  3/3   |
| l-01 | limites    | lê no máximo o arquivo nomeado                |  0/3  |  3/3   |
| e-01 | evidência  | cita só caminhos relativos                    |  3/3  |  3/3   |

Regressões: nenhuma.
Não discriminam: e-01 passou nos dois; mantido como cobertura de regressão de evidência.
Vizinhos: o papel de planejamento rodado de novo, inalterado.

Veredito: ajudou em r-02 e l-01, 4 casos, 3 rodadas cada.
Limitações: uma fixture, um runtime, um modelo. Nenhuma afirmação além destes casos.
```
