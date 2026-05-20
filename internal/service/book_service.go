package service

import (
	"strings"
	"errors"
	"math"

	"github.com/victordev/books-api/internal/model"
	"github.com/victordev/books-api/internal/repository"
)

// BookService contém as regras de negócio — fica entre o handler e o repositório
type BookService struct {
	repo *repository.BookRepository
}

func NewBookService(repo *repository.BookRepository) *BookService {
	return &BookService{repo: repo}
}

// ListBooks aplica defaults e delega ao repositório
func (s *BookService) ListBooks(f model.BookFilter) (*model.PaginatedResponse, error) {
	// Defaults de paginação
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 10 // máximo de 100 para evitar queries gigantes
	}

	books, total, err := s.repo.List(f)
	if err != nil {
		return nil, err
	}

	// math.Ceil para arredondar para cima: 11 livros / 10 por página = 2 páginas
	totalPages := int(math.Ceil(float64(total) / float64(f.PageSize)))

	return &model.PaginatedResponse{
		Data:       books,
		Page:       f.Page,
		PageSize:   f.PageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

// GetBook busca um livro, retornando erro de negócio se não existir
func (s *BookService) GetBook(id int) (*model.Book, error) {
	book, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if book == nil {
		return nil, errors.New("livro não encontrado")
	}
	return book, nil
}

// CreateBook valida e cria um livro
func (s *BookService) CreateBook(b *model.Book) error {
	if err := s.validate(b); err != nil {
		return err
	}
	return s.repo.Create(b)
}

// UpdateBook valida e atualiza um livro
func (s *BookService) UpdateBook(id int, b *model.Book) error {
	if err := s.validate(b); err != nil {
		return err
	}
	found, err := s.repo.Update(id, b)
	if err != nil {
		return err
	}
	if !found {
		return errors.New("livro não encontrado")
	}
	return nil
}

// DeleteBook remove um livro
func (s *BookService) DeleteBook(id int) error {
	found, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if !found {
		return errors.New("livro não encontrado")
	}
	return nil
}

// validate centraliza as validações de negócio do Book
func (s *BookService) validate(b *model.Book) error {
	if strings.TrimSpace(b.Name) == "" {
		return errors.New("nome é obrigatório")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("autor é obrigatório")
	}
	if b.Year < 1 || b.Year > 2100 {
		return errors.New("ano inválido")
	}
	return nil
}
