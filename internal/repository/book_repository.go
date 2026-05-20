package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/victordev/books-api/internal/model"
)

// BookRepository encapsula toda a lógica de acesso ao banco de dados
type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

// List busca livros com filtros, paginação e ordenação
func (r *BookRepository) List(f model.BookFilter) ([]model.Book, int, error) {
	// Validação de campos permitidos para ordenação (evita SQL injection)
	allowedSortFields := map[string]string{
		"name":        "name",
		"author":      "author",
		"masterpiece": "masterpiece",
	}
	sortField, ok := allowedSortFields[f.SortBy]
	if !ok {
		sortField = "name"
	}

	sortOrder := "ASC"
	if strings.ToUpper(f.SortOrder) == "DESC" {
		sortOrder = "DESC"
	}

	// Construção dinâmica do WHERE com args posicionais ($1, $2...)
	// Isso é FUNDAMENTAL em Go: nunca concatenar valores na query (SQL injection!)
	var conditions []string
	var args []interface{}
	argIdx := 1 // PostgreSQL usa $1, $2... em vez de ?

	if f.Author != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(author) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+f.Author+"%")
		argIdx++
	}

	if f.Masterpiece != nil {
		conditions = append(conditions, fmt.Sprintf("masterpiece = $%d", argIdx))
		args = append(args, *f.Masterpiece)
		argIdx++
	}

	if f.Year != nil {
		conditions = append(conditions, fmt.Sprintf("year = $%d", argIdx))
		args = append(args, *f.Year)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Query para contar o total (para calcular total_pages)
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM books %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao contar livros: %w", err)
	}

	// OFFSET = quantos registros pular
	// Página 1 → OFFSET 0, Página 2 → OFFSET 10, etc.
	offset := (f.Page - 1) * f.PageSize

	// Query principal com ORDER BY, LIMIT e OFFSET
	query := fmt.Sprintf(
		"SELECT id, name, author, year, masterpiece FROM books %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		whereClause, sortField, sortOrder, argIdx, argIdx+1,
	)
	args = append(args, f.PageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao listar livros: %w", err)
	}
	defer rows.Close() // IMPORTANTE: sempre fechar rows para não vazar conexões

	var books []model.Book
	for rows.Next() {
		var b model.Book
		if err := rows.Scan(&b.ID, &b.Name, &b.Author, &b.Year, &b.Masterpiece); err != nil {
			return nil, 0, fmt.Errorf("erro ao ler linha: %w", err)
		}
		books = append(books, b)
	}

	// Verificar se houve erro durante a iteração
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("erro ao iterar resultados: %w", err)
	}

	return books, total, nil
}

// GetByID busca um livro pelo ID
func (r *BookRepository) GetByID(id int) (*model.Book, error) {
	var b model.Book
	query := "SELECT id, name, author, year, masterpiece FROM books WHERE id = $1"
	err := r.db.QueryRow(query, id).Scan(&b.ID, &b.Name, &b.Author, &b.Year, &b.Masterpiece)
	if err == sql.ErrNoRows {
		return nil, nil // não é erro — simplesmente não existe
	}
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar livro: %w", err)
	}
	return &b, nil
}

// Create insere um novo livro e retorna o ID gerado
func (r *BookRepository) Create(b *model.Book) error {
	query := `
		INSERT INTO books (name, author, year, masterpiece)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	// RETURNING id → PostgreSQL retorna o id gerado automaticamente
	return r.db.QueryRow(query, b.Name, b.Author, b.Year, b.Masterpiece).Scan(&b.ID)
}

// Update atualiza um livro existente, retorna false se não encontrado
func (r *BookRepository) Update(id int, b *model.Book) (bool, error) {
	query := `
		UPDATE books
		SET name = $1, author = $2, year = $3, masterpiece = $4
		WHERE id = $5
	`
	result, err := r.db.Exec(query, b.Name, b.Author, b.Year, b.Masterpiece, id)
	if err != nil {
		return false, fmt.Errorf("erro ao atualizar livro: %w", err)
	}

	// RowsAffected nos diz se alguma linha foi de fato modificada
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

// Delete remove um livro por ID, retorna false se não encontrado
func (r *BookRepository) Delete(id int) (bool, error) {
	result, err := r.db.Exec("DELETE FROM books WHERE id = $1", id)
	if err != nil {
		return false, fmt.Errorf("erro ao deletar livro: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}
