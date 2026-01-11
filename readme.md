# Article Project

Simple Go REST API for creating and retrieving articles.
Built with **Chi**, **Clean Architecture**, and **UUIDv7** for article IDs.

## Features

- POST `/article` — create a new article (title only, returns ID and createdAt)
- GET `/article/{id}` — retrieve article by ID
- Graceful shutdown
- Structured JSON logging with request IDs
- Environment-based configuration via `.env`

## Requirements

- Go 1.21+
- Make
- Git

## Run

1. Clone the repository:

```bash
git clone git@github-victoria-2026:victoria-2026/article-project.git
cd article-project
```

2. Copy environment file:

```bash
cp .env.example .env
```

3. Install dependencies:

```bash
go mod tidy
```

4. Start the server:

```bash
make run
```

Server will start on the port defined in `.env` (default `8080`).