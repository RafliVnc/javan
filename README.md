# Javan

Javan is a Go REST API for simple inventory management. It manages products, incoming stock, outgoing stock, and database-level stock mutation records.

## Stack

- Go 1.23.4
- Fiber
- GORM
- PostgreSQL
- Viper
- Logrus
- Validator

## Features

- Product CRUD
- Stock-in CRUD
- Stock-out CRUD
- Stock mutation history by product
- Pagination support for list endpoints
- OpenAPI specification in `api/apispec.json`
- PostgreSQL migrations in `migrations/`

## Project Structure

```text
api/            OpenAPI specification
cmd/            Application entrypoint
internal/       Application code
migrations/     Database migrations
```

## Configuration

Copy the example config and adjust it for your local database:

```bash
cp config.example.json config.json
```

The application reads `config.json` from the project root. Important settings:

```json
{
  "web": {
    "port": 3000
  },
  "database": {
    "username": "rafli",
    "password": "P@ssw0rd",
    "host": "localhost",
    "port": 54320,
    "name": "javan"
  }
}
```

## Database

Create a PostgreSQL database that matches `database.name` in `config.json`, then run the migration in:

```text
migrations/20260702044759_init_db.up.sql
```

The migration creates:

- `products`
- `stockIn`
- `stockInItems`
- `stockOut`
- `stockOutItems`
- `stockMutations`

## Run

Start the API:

```bash
go run ./cmd
```

By default the server listens on:

```text
http://localhost:3000
```

## API Endpoints

### Products

```text
GET    /api/products
GET    /api/products/{id}
POST   /api/products
PUT    /api/products/{id}
DELETE /api/products/{id}
```

### Stock In

```text
GET    /api/stockIn
GET    /api/stockIn/{id}
POST   /api/stockIn
PUT    /api/stockIn/{id}
DELETE /api/stockIn/{id}
```

### Stock Out

```text
GET    /api/stockOut
GET    /api/stockOut/{id}
POST   /api/stockOut
PUT    /api/stockOut/{id}
DELETE /api/stockOut/{id}
```

### Stock Mutation

```text
GET    /api/stockMutation
```

Supported query parameters:

```text
page      required, minimum 1
perPage   required, minimum 1
name      optional product name filter
startDate optional mutation start date, format YYYY-MM-DD
endDate   optional mutation end date, format YYYY-MM-DD
```

For full request and response schemas, see:

```text
api/apispec.json
```

## Development Notes

- `config.json` is ignored because it may contain local secrets.
- `main.exe` is ignored as a local build artifact.
