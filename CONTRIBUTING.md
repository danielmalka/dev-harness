# Contribuindo

## Fontes e pacote

As fontes canônicas são `.agents/`, `.skills/`, `.commands/`, `templates/` e `profiles/`. Edite essas pastas, nunca o pacote gerado.

`dist/` vem de `go run ./cmd/dh build` e nunca é editado à mão. Rode o build depois de mudar uma fonte e faça o commit do `dist/` regenerado junto com ela.

## Checagens

Rode as três antes de abrir um pull request:

```bash
go test ./...
go run ./cmd/dh validate .
go run ./cmd/dh build
```

A CI também roda `claude plugin test dist/claude-code/dev-harness` (job `mods` em `.github/workflows/ci.yml`), os testes dos mods. Rode-o antes do PR quando mexer em `adapters/claude-code/plugin/hooks/`; ele precisa só da CLI, sem login.

Depois do build, `git diff dist/` deve mostrar só os arquivos que o build regenera. Se o PR toca `cmd/`, `internal/`, `go.mod` ou `dist/*/bin`, confira também num clone limpo (`git clone . <tmp>`, build lá e `sha256` dos binários iguais aos da árvore) antes do push.

Um teste ou uma fixture que precisa de um segredo falso com o formato de um provedor real (chave do Google, token do GitHub ou do Slack, chave da AWS, `sk-`, chave privada PEM, JWT, URL com senha) monta o valor em tempo de execução, por concatenação de pedaços (veja `fakeSecrets` em `internal/harness/fake_secrets_test.go`). Nenhum literal do repositório pode ter o formato do provedor: o GitHub Secret Scanning e o `gitleaks` leem o texto-fonte, e o `TestNoProviderShapedSecretLiteralsInTests` reprova o literal. Confira com `gitleaks detect --no-git`.

## Commits

Use Conventional Commits em inglês (`feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `perf`, `build`, `ci`). Mantenha a mensagem curta e não mencione IA em commits, pull requests nem notas de release.

## Arquivo de regras

`AGENTS.md` é o arquivo de regras canônico do repositório. Ele é escrito em português (pt-br). `CLAUDE.md` apenas o importa.

## Ferramentas

O kit é um plugin para o Claude Code. O arquivo de marketplace dele é `.claude-plugin/marketplace.json`.
