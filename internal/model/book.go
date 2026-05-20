package model

// Book representa um livro no sistema
type Book struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Author      string `json:"author"`
	Year        int    `json:"year"`
	Masterpiece bool   `json:"masterpiece"`
}

// BookFilter contém os parâmetros de filtro, paginação e ordenação
type BookFilter struct {
	Author      string
	Masterpiece *bool  // ponteiro para diferenciar "não informado" de false
	Year        *int
	Page        int
	PageSize    int
	SortBy      string // "name", "author", "masterpiece"
	SortOrder   string // "asc", "desc"
}

// PaginatedResponse é o envelope de resposta com metadados de paginação
type PaginatedResponse struct {
	Data       []Book `json:"data"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalItems int    `json:"total_items"`
	TotalPages int    `json:"total_pages"`
}
