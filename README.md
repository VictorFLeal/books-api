# 📚 Books API

API REST em Go para gerenciamento de livros, com PostgreSQL, Docker e seed automático.

---

## 🗂️ Estrutura do projeto

```
books-api/
├── cmd/
│   └── api/
│       ├── main.go              → entrypoint: conexão, migrations, servidor HTTP
│       └── seed.go              → dados iniciais inseridos automaticamente
├── internal/
│   ├── handler/
│   │   └── book_handler.go      → recebe requests HTTP, valida inputs
│   ├── service/
│   │   └── book_service.go      → regras de negócio, validações, paginação
│   ├── repository/
│   │   └── book_repository.go   → queries SQL, filtros dinâmicos
│   └── model/
│       └── book.go              → structs Book, BookFilter, PaginatedResponse
├── Dockerfile                   → build multi-stage (builder + runtime mínimo)
├── compose.yaml                 → orquestra API + PostgreSQL
├── go.mod
├── go.sum
└── README.md
```

---

## 🚀 Como rodar

### Pré-requisito único

- [Docker Desktop](https://www.docker.com/products/docker-desktop) instalado e rodando

### 1. Descompacte e entre na pasta

```bash
unzip books-api.zip
cd books-api
```

### 2. Suba tudo com um comando

```bash
docker compose up --build
```

O que acontece automaticamente:
1. PostgreSQL sobe e passa pelo healthcheck
2. A API compila dentro do Docker (sem precisar de Go instalado)
3. A tabela `books` é criada automaticamente
4. ~100 livros são inseridos via seed
5. API disponível em **http://localhost:8080**

### 3. Parar

```bash
docker compose down          # para os containers
docker compose down -v       # para e apaga os dados do banco
```

---

## 📡 Endpoints

| Método | Rota         | Descrição        |
|--------|--------------|------------------|
| GET    | /books       | Listar livros    |
| POST   | /books       | Criar livro      |
| PUT    | /books/{id}  | Atualizar livro  |
| DELETE | /books/{id}  | Deletar livro    |

---

## 🔍 Parâmetros de listagem (GET /books)

| Parâmetro     | Tipo   | Padrão | Descrição                                          |
|---------------|--------|--------|----------------------------------------------------|
| `page`        | int    | 1      | Página atual                                       |
| `page_size`   | int    | 10     | Itens por página (máx. 100)                        |
| `author`      | string | -      | Filtra por autor (parcial, case-insensitive)        |
| `year`        | int    | -      | Filtra por ano exato                               |
| `masterpiece` | bool   | -      | Filtra por obra-prima (`true` ou `false`)          |
| `sort_by`     | string | name   | Ordena por `name`, `author` ou `masterpiece`       |
| `sort_order`  | string | asc    | Direção: `asc` ou `desc`                           |

---

## 🧪 Testando com curl

### Listar (padrão: página 1, 10 livros)

```bash
curl http://localhost:8080/books
```

### Paginar

```bash
curl "http://localhost:8080/books?page=2&page_size=5"
```

### Filtrar por autor (busca parcial)

```bash
curl "http://localhost:8080/books?author=Machado"
```

### Filtrar por ano

```bash
curl "http://localhost:8080/books?year=1949"
```

### Filtrar obras-primas

```bash
curl "http://localhost:8080/books?masterpiece=true"
```

### Ordenar por autor (Z → A)

```bash
curl "http://localhost:8080/books?sort_by=author&sort_order=desc"
```

### Combinar filtros + paginação + ordenação

```bash
curl "http://localhost:8080/books?author=Jorge&sort_by=year&sort_order=asc&page=1&page_size=5"
```

---

### Criar livro

```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "name": "O Senhor dos Anéis",
    "author": "J.R.R. Tolkien",
    "year": 1954,
    "masterpiece": true
  }'
```

**Resposta (201 Created):**
```json
{
  "id": 101,
  "name": "O Senhor dos Anéis",
  "author": "J.R.R. Tolkien",
  "year": 1954,
  "masterpiece": true
}
```

---

### Atualizar livro

```bash
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Cien años de soledad",
    "author": "Gabriel García Márquez",
    "year": 1967,
    "masterpiece": true
  }'
```

---

### Deletar livro

```bash
curl -X DELETE http://localhost:8080/books/1
```

**Resposta:**
```json
{ "message": "livro deletado com sucesso" }
```

---

## 📦 Formato da resposta de listagem

```json
{
  "data": [
    {
      "id": 9,
      "name": "1984",
      "author": "George Orwell",
      "year": 1949,
      "masterpiece": false
    }
  ],
  "page": 1,
  "page_size": 10,
  "total_items": 100,
  "total_pages": 10
}
```

---

## ⚙️ Variáveis de ambiente

Já configuradas no `compose.yaml`. Para rodar sem Docker (requer Go e PostgreSQL locais):

```bash
export DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=booksdb PORT=8080
go run ./cmd/api
```
