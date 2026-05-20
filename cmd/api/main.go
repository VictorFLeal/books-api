package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/victordev/books-api/internal/handler"
	"github.com/victordev/books-api/internal/repository"
	"github.com/victordev/books-api/internal/service"
)

func main() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "booksdb"),
	)

	db, err := connectWithRetry(dsn, 10, 2*time.Second)
	if err != nil {
		log.Fatalf("Não foi possível conectar ao banco: %v", err)
	}
	defer db.Close()

	log.Println("✅ Conectado ao banco de dados")

	if err := runMigrations(db); err != nil {
		log.Fatalf("Erro nas migrations: %v", err)
	}

	log.Println("✅ Migrations executadas")

	repo := repository.NewBookRepository(db)
	svc := service.NewBookService(repo)
	h := handler.NewBookHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	port := getEnv("PORT", "8080")
	log.Printf("🚀 Servidor rodando em http://localhost:%s", port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}

func connectWithRetry(dsn string, maxRetries int, delay time.Duration) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 1; i <= maxRetries; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			if err = db.Ping(); err == nil {
				return db, nil
			}
		}
		log.Printf("Tentativa %d/%d falhou: %v. Aguardando %v...", i, maxRetries, err, delay)
		time.Sleep(delay)
	}
	return nil, fmt.Errorf("falha após %d tentativas: %w", maxRetries, err)
}

func runMigrations(db *sql.DB) error {
	createTable := `
		CREATE TABLE IF NOT EXISTS books (
			id          SERIAL PRIMARY KEY,
			name        VARCHAR(255) NOT NULL,
			author      VARCHAR(255) NOT NULL,
			year        INTEGER      NOT NULL,
			masterpiece BOOLEAN      NOT NULL DEFAULT false
		);
	`
	if _, err := db.Exec(createTable); err != nil {
		return fmt.Errorf("erro ao criar tabela: %w", err)
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM books").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		log.Printf("Tabela já contém %d livros, pulando seed.", count)
		return nil
	}

	log.Println("Populando banco com dados iniciais...")
	return seedBooks(db)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
