package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/victordev/books-api/internal/model"
	"github.com/victordev/books-api/internal/service"
)

// BookHandler recebe requests HTTP e delega ao service
type BookHandler struct {
	svc *service.BookService
}

func NewBookHandler(svc *service.BookService) *BookHandler {
	return &BookHandler{svc: svc}
}

// RegisterRoutes registra todas as rotas no mux
// Go padrão usa net/http — sem framework externo
func (h *BookHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/books", h.handleBooks)
	mux.HandleFunc("/books/", h.handleBookByID) // a barra no final captura /books/{id}
}

// handleBooks roteia GET /books e POST /books
func (h *BookHandler) handleBooks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listBooks(w, r)
	case http.MethodPost:
		h.createBook(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "método não permitido")
	}
}

// handleBookByID roteia PUT e DELETE /books/{id}
func (h *BookHandler) handleBookByID(w http.ResponseWriter, r *http.Request) {
	// Extrai o ID da URL: /books/42 → "42"
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	switch r.Method {
	case http.MethodPut:
		h.updateBook(w, r, id)
	case http.MethodDelete:
		h.deleteBook(w, r, id)
	default:
		respondError(w, http.StatusMethodNotAllowed, "método não permitido")
	}
}

// listBooks — GET /books?author=X&masterpiece=true&year=1984&page=1&page_size=10&sort_by=name&sort_order=asc
func (h *BookHandler) listBooks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query() // lê os query params da URL

	filter := model.BookFilter{
		Author:    q.Get("author"),
		SortBy:    q.Get("sort_by"),
		SortOrder: q.Get("sort_order"),
	}

	// Converte page e page_size — são opcionais, o service aplica os defaults
	if p := q.Get("page"); p != "" {
		filter.Page, _ = strconv.Atoi(p)
	}
	if ps := q.Get("page_size"); ps != "" {
		filter.PageSize, _ = strconv.Atoi(ps)
	}

	// masterpiece é *bool — só filtra se o param foi enviado
	if mp := q.Get("masterpiece"); mp != "" {
		val, err := strconv.ParseBool(mp)
		if err != nil {
			respondError(w, http.StatusBadRequest, "masterpiece deve ser true ou false")
			return
		}
		filter.Masterpiece = &val
	}

	// year é *int — só filtra se o param foi enviado
	if y := q.Get("year"); y != "" {
		val, err := strconv.Atoi(y)
		if err != nil {
			respondError(w, http.StatusBadRequest, "year deve ser um número")
			return
		}
		filter.Year = &val
	}

	result, err := h.svc.ListBooks(filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// createBook — POST /books
func (h *BookHandler) createBook(w http.ResponseWriter, r *http.Request) {
	var book model.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	if err := h.svc.CreateBook(&book); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, book)
}

// updateBook — PUT /books/{id}
func (h *BookHandler) updateBook(w http.ResponseWriter, r *http.Request, id int) {
	var book model.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	if err := h.svc.UpdateBook(id, &book); err != nil {
		// Erro de "não encontrado" → 404, outros → 400
		if errors.Is(err, errors.New("livro não encontrado")) || err.Error() == "livro não encontrado" {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	book.ID = id
	respondJSON(w, http.StatusOK, book)
}

// deleteBook — DELETE /books/{id}
func (h *BookHandler) deleteBook(w http.ResponseWriter, r *http.Request, id int) {
	if err := h.svc.DeleteBook(id); err != nil {
		if err.Error() == "livro não encontrado" {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "livro deletado com sucesso"})
}

// ── Helpers de resposta ──────────────────────────────────────────────────────

// respondJSON serializa v como JSON e escreve na resposta
func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// respondError responde com um objeto {"error": "mensagem"} e o status code
func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}
