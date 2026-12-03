# Exemplos de referência (domínio `book`)

Lidos sob demanda pela skill `go-way` (seção 2). Forma mínima de um pacote de domínio; o código real do projeto pode ter mais campos e operações.

## `internal/book/book.go`

```go
package book

import "context"

// Book representa a entidade de domínio pura.
type Book struct {
	ID     string
	Title  string
	Author string
}

// UseCase define as operações de negócio permitidas.
type UseCase interface {
	Create(ctx context.Context, b Book) error
	FindByID(ctx context.Context, id string) (Book, error)
}

// Repository define o contrato abstrato para a persistência.
type Repository interface {
	Save(ctx context.Context, b Book) error
	GetByID(ctx context.Context, id string) (Book, error)
}
```

## `internal/book/service.go`

```go
package book

import (
	"context"
	"errors"
)

var ErrInvalidTitle = errors.New("o título do livro não pode ser vazio")

type service struct {
	repo Repository
}

// NewService injeta o repositório e retorna a interface do caso de uso.
func NewService(r Repository) UseCase {
	return &service{
		repo: r,
	}
}

func (s *service) Create(ctx context.Context, b Book) error {
	if b.Title == "" {
		return ErrInvalidTitle
	}
	return s.repo.Save(ctx, b)
}

func (s *service) FindByID(ctx context.Context, id string) (Book, error) {
	return s.repo.GetByID(ctx, id)
}
```

O serviço não trata, não engole e não loga o erro do repositório: devolve como veio. Se precisar de contexto, embrulha (`fmt.Errorf("buscar livro %s: %w", id, err)`), e o erro segue até o `main` (regra 5.2).
