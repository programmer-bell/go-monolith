# Go-Monolith

A learning project for building a production-grade monolithic classifieds marketplace API in Go.

## Run locally

1. Copy the environment template:
   ```sh
   cp .env.example .env
   ```
2. Start PostgreSQL:
   ```sh
   docker compose up -d postgres
   ```
3. Apply migrations:
   ```sh
   make migrate-up
   ```
4. Run the API:
   ```sh
   make run
   ```

The API listens on `http://localhost:8080`.

## Tests

```sh
make test
```

## Docker

```sh
docker compose up -d postgres
docker build -t go-monolith .
docker run --env-file .env -p 8080:8080 go-monolith
```
