# FFlames Server

A production-ready Go backend server with MVC architecture for the FFlames messaging application.

## Features

- **MVC Architecture**: Clean separation of concerns with models, views, controllers, and routes
- **Template Rendering**: Go's `html/template` for server-side rendering
- **RESTful JSON API**: Standard REST endpoints for programmatic access
- **HTMX Support**: HTML fragment endpoints for seamless HTMX integration
- **Middleware Stack**: CORS, logging, recovery, and method filtering
- **Environment Configuration**: .env file support for flexible deployment
- **Database Support**: GORM ORM with pgx driver for Postgres (Neon DB)
- **Raw SQL Support**: Direct pgx pool access for performance-critical queries
- **Database Migrations**: golang-migrate for version-controlled schema management
- **Service Integration**: Redis, Kafka, RabbitMQ, and Typesense client support
- **No Node.js Required**: Pure Go tooling for formatting and development

## Project Structure

```
apps/server/
├── config/                 # Configuration management
│   └── config.go          # Config loader and struct
├── controllers/           # Request handlers
│   ├── message_controller.go
│   └── page_controller.go # Page rendering
├── database/              # Database management
│   ├── database.go        # GORM + pgx initialization
│   └── migrations/        # SQL migration files
├── middlewares/           # HTTP middlewares
│   ├── cors.go           # CORS middleware
│   ├── logger.go         # Request logging
│   ├── method_filter.go  # HTTP method filtering
│   └── recovery.go       # Panic recovery
├── models/               # Data models and business logic
│   └── message.go        # Message model and store
├── routes/               # Route definitions
│   └── routes.go         # All application routes
├── services/             # External service clients
│   ├── redis/            # Redis client
│   ├── kafka/            # Kafka producer/consumer
│   ├── rabbitmq/         # RabbitMQ client
│   └── typesense/        # Typesense client (sessions & access logs)
├── views/                # Template rendering
│   └── renderer.go       # Template initialization
├── .env                  # Environment variables
├── go.mod                # Go module definition
├── main.go               # Application entry point
├── Makefile              # Build commands
├── CONTRIBUTING.md       # Contribution guidelines
└── README.md             # This file
```

## Quick Start

### Prerequisites
- Go 1.21 or higher
- Make
- Redis (required for server operation)
- **No Node.js required!**

### Installation

From the monorepo root:
```bash
make setup
```

Or manually:
```bash
# Install Go formatting tools
cd apps/server
make install-tools

# Install git hooks (from monorepo root)
cd ../..
make install-hooks
```

### Running the Server

```bash
# From monorepo root
make dev-server

# Or from apps/server directory
cd apps/server
make run
# or
go run .
```

The server will start on `http://localhost:8080`

## Configuration

Edit `.env` to configure the server:

```env
# Server Configuration
PORT=8080
HOST=localhost
ENV=development
STATIC_DIR=../client/static
TEMPLATES_DIR=../client/templates

# CORS
CORS_ENABLED=true
CORS_ALLOWED_ORIGINS=*

# Database (Neon Postgres)
DATABASE_URL=postgresql://user:password@host/database?sslmode=require

# Redis (Required)
REDIS_URL=localhost:6379
REDIS_PASSWORD=

# Kafka
KAFKA_ENABLED=false
KAFKA_BROKERS=localhost:9092

# RabbitMQ
RABBITMQ_ENABLED=false
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# Typesense (For Sessions and Access Logs)
TYPESENSE_ENABLED=false
TYPESENSE_HOST=localhost
TYPESENSE_PORT=8108
TYPESENSE_API_KEY=
```

**Note:** Paths are relative to the `apps/server/` directory.

## Development Commands

All commands from `apps/server/` directory:

```bash
make help          # Show all available commands
make install-tools # Install Go formatting tools (gofmt, goimports)
make fmt           # Format all Go files
make fmt-check     # Check if files are formatted
make run           # Run the server
make test          # Run tests
make build         # Build binary (output: fflames-server)
make clean         # Remove build artifacts

# Database migration commands
make migrate-create name=create_users_table  # Create new migration
make migrate-up                              # Run all pending migrations
make migrate-down                            # Rollback last migration
make migrate-version                         # Show current migration version
make migrate-force version=1                 # Force migration version
make migrate-drop                            # Drop all database tables
```

From monorepo root:

```bash
make dev-server    # Run server
make format        # Format all code
make test          # Run all tests
make build         # Build server binary to bin/server
```

## Database Management

### Database Setup

The server supports both GORM ORM and raw pgx queries for Postgres databases (optimized for Neon DB).

#### Configure Database Connection

Set your Neon Postgres connection string in `.env`:

```env
DATABASE_URL=postgresql://user:password@ep-xxx.us-east-2.aws.neon.tech/dbname?sslmode=require
```

#### Using GORM (ORM)

GORM provides a high-level API for database operations:

```go
import "fflames-server/database"

// Get the GORM instance
db := database.GetDB()

// Define a model
type User struct {
    ID        uint   `gorm:"primarykey"`
    Email     string `gorm:"uniqueIndex;not null"`
    Username  string `gorm:"uniqueIndex;not null"`
    CreatedAt time.Time
}

// CRUD operations
db.Create(&user)           // Insert
db.First(&user, 1)         // Find by ID
db.Where("email = ?", email).First(&user)  // Query
db.Save(&user)             // Update
db.Delete(&user)           // Delete
```

#### Using Raw pgx (Performance)

For performance-critical queries, use the pgx pool directly:

```go
import (
    "context"
    "fflames-server/database"
)

pool := database.GetPgxPool()

// Execute a query
rows, err := pool.Query(context.Background(),
    "SELECT id, email, username FROM users WHERE is_active = $1", true)
defer rows.Close()

for rows.Next() {
    var id int
    var email, username string
    rows.Scan(&id, &email, &username)
}

// Execute a single-row query
var count int
err := pool.QueryRow(context.Background(),
    "SELECT COUNT(*) FROM users").Scan(&count)

// Execute a statement
_, err := pool.Exec(context.Background(),
    "UPDATE users SET is_active = $1 WHERE id = $2", false, userID)
```

### Database Migrations

Migrations are managed using [golang-migrate](https://github.com/golang-migrate/migrate) with SQL files.

#### Create a New Migration

```bash
make migrate-create name=create_users_table
```

This creates two files in `database/migrations/`:
- `000001_create_users_table.up.sql` - Applied when migrating forward
- `000001_create_users_table.down.sql` - Applied when rolling back

#### Write Migration SQL

**Up migration** (`000001_create_users_table.up.sql`):
```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
```

**Down migration** (`000001_create_users_table.down.sql`):
```sql
DROP INDEX IF EXISTS idx_users_email;
DROP TABLE IF EXISTS users;
```

#### Run Migrations

Ensure `DATABASE_URL` is set in your environment or `.env` file, then:

```bash
# Apply all pending migrations
make migrate-up

# Rollback the last migration
make migrate-down

# Check current migration version
make migrate-version
```

#### Migration Best Practices

1. **Always create both up and down migrations** - Ensure rollbacks work correctly
2. **Use transactions when possible** - Wrap DDL statements in transactions for atomicity
3. **Test migrations on a copy** - Never run untested migrations on production
4. **Keep migrations small** - One logical change per migration
5. **Never modify existing migrations** - Create new migrations to fix issues

#### Syncing Schema with Database

To sync your local schema with the database:

1. Create a migration for your changes:
   ```bash
   make migrate-create name=add_user_fields
   ```

2. Write the SQL in the `.up.sql` file:
   ```sql
   ALTER TABLE users ADD COLUMN first_name VARCHAR(100);
   ALTER TABLE users ADD COLUMN last_name VARCHAR(100);
   ```

3. Write the rollback in the `.down.sql` file:
   ```sql
   ALTER TABLE users DROP COLUMN last_name;
   ALTER TABLE users DROP COLUMN first_name;
   ```

4. Apply the migration:
   ```bash
   make migrate-up
   ```

## External Services

### Redis (Required)

Redis is required for the server to run. Configure it in `.env`:
```env
REDIS_URL=your-redis-host:6379
REDIS_PASSWORD=your-password
```

Usage:
```go
import "fflames-server/services/redis"

client := redis.GetClient()
client.Set(ctx, "key", "value", 0)
val, err := client.Get(ctx, "key").Result()
```

### Kafka

Enable Kafka in `.env`:
```env
KAFKA_ENABLED=true
KAFKA_BROKERS=broker1:9092,broker2:9092
```

Usage:
```go
import "fflames-server/services/kafka"

// Publish messages
writer := kafka.GetWriter()
err := writer.WriteMessages(ctx, kafka.Message{
    Topic: "my-topic",
    Value: []byte("message"),
})

// Consume messages
reader := kafka.NewReader("my-topic", "consumer-group")
defer reader.Close()

for {
    msg, err := reader.ReadMessage(ctx)
    // Process message
}
```

### RabbitMQ

Enable RabbitMQ in `.env`:
```env
RABBITMQ_ENABLED=true
RABBITMQ_URL=amqp://user:password@host:5672/
```

Usage:
```go
import "fflames-server/services/rabbitmq"

ch := rabbitmq.GetChannel()
queue, _ := rabbitmq.DeclareQueue("my-queue")

// Publish
ch.Publish("", queue.Name, false, false, amqp.Publishing{
    ContentType: "text/plain",
    Body:        []byte("message"),
})

// Consume
msgs, _ := ch.Consume(queue.Name, "", true, false, false, false, nil)
for msg := range msgs {
    // Process message
}
```

### Typesense

Typesense is used for storing sessions and access logs with fast search capabilities.

Enable Typesense in `.env`:
```env
TYPESENSE_ENABLED=true
TYPESENSE_HOST=localhost
TYPESENSE_PORT=8108
TYPESENSE_API_KEY=your-api-key
```

Usage:
```go
import "fflames-server/services/typesense"

client := typesense.GetClient()

// Index a session document
ctx := context.Background()
sessionDoc := map[string]interface{}{
    "session_id": "sess_123",
    "cookie_id": "cookie_456",
    "user_agent": "Mozilla/5.0...",
    "created_at": time.Now().Unix(),
    "updated_at": time.Now().Unix(),
}
client.Collection("sessions").Documents().Create(ctx, sessionDoc)

// Search sessions
searchParams := &api.SearchCollectionParams{
    Q:       "sess_123",
    QueryBy: "session_id",
}
result, _ := client.Collection("sessions").Documents().Search(ctx, searchParams)
```

**Collections:**
- `sessions`: Stores user session data (session_id, cookie_id, user_agent, timestamps)
- `access_logs`: Stores content access logs (content_id, accessor_user_id, req_data, res_data, created_at)

## Code Formatting

The project uses **tabs-only** indentation.

### Automatic Formatting

Git hooks automatically format Go code:
- **Pre-commit**: Formats staged files before commit
- **Pre-push**: Formats all files before push

Install hooks:
```bash
cd ../../  # Go to monorepo root
make install-hooks
```

### Manual Formatting

```bash
make fmt        # Format all Go files
make fmt-check  # Check formatting without changes
```

## API Endpoints

### Pages
- `GET /` - Render home page using templates

### JSON API
- `GET /api/messages` - Get all messages as JSON
- `POST /api/message` - Add a new message
  ```bash
  curl -X POST http://localhost:8080/api/message \
    -H "Content-Type: application/json" \
    -d '{"content":"Hello, World!"}'
  ```

### HTMX API
- `GET /htmx/messages` - Get messages as HTML fragments
- `POST /htmx/add-message` - Add message from form data
  ```bash
  curl -X POST http://localhost:8080/htmx/add-message \
    -d "message=Hello from HTMX"
  ```

### Utility
- `GET /health` - Health check endpoint
  ```bash
  curl http://localhost:8080/health
  # {"status":"ok"}
  ```

### Static Files
- `GET /static/*` - Serves static assets (CSS, JS, images)

## Middleware Stack

Request flow:

```
Request → Recovery → CORS → Logger → Router → Controller → Response
```

1. **Recovery**: Catches panics and returns 500 errors
2. **CORS**: Handles cross-origin requests
3. **Logger**: Logs all HTTP requests with timing
4. **Method Filter**: Restricts routes to specific HTTP methods (per-route)

## Template System

The server uses Go's `html/template` package:

### Template Structure
```
apps/client/templates/
├── layout.html           # Base layout
├── pages/
│   └── home.html        # Page templates
└── partials/
    ├── message-form.html
    ├── messages-list.html
    └── refresh-button.html
```

### Adding a New Page

1. Create template in `apps/client/templates/pages/new-page.html`
2. Add controller method:
   ```go
   func (pc *PageController) NewPage(w http.ResponseWriter, r *http.Request) {
       data := map[string]interface{}{
           "Title": "New Page",
       }
       views.RenderTemplate(w, "new-page.html", data)
   }
   ```
3. Add route in `routes/routes.go`
   ```go
   mux.Handle("/new-page", middlewares.Logger(http.HandlerFunc(pageController.NewPage)))
   ```

## Adding New Features

### New Endpoint

1. **Create controller method** in `controllers/`
2. **Add route** in `routes/routes.go`
3. **Update model** if needed in `models/`
4. **Add tests**

### New Middleware

1. Create middleware in `middlewares/`
2. Apply globally in `main.go` or per-route in `routes/routes.go`

Example middleware:
```go
func MyMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Pre-processing
        next.ServeHTTP(w, r)
        // Post-processing
    })
}
```

## Testing

Run tests:
```bash
make test
# or
go test -v ./...
```

Run with coverage:
```bash
go test -v -cover ./...
```

## Building

Build binary:
```bash
make build
# Creates: fflames-server
```

Build from monorepo root:
```bash
make build
# Creates: bin/server
```

Run binary:
```bash
# From apps/server/
./fflames-server

# From monorepo root
./bin/server
```

## Environment Variables

### Server Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `HOST` | `localhost` | Server host |
| `ENV` | `development` | Environment (development/production) |
| `STATIC_DIR` | `../client/static` | Static files directory |
| `TEMPLATES_DIR` | `../client/templates` | Templates directory |
| `CORS_ENABLED` | `true` | Enable CORS |
| `CORS_ALLOWED_ORIGINS` | `*` | Allowed CORS origins |

### Database Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | - | Postgres connection string (e.g., for Neon DB) |

### Service Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `REDIS_URL` | `localhost:6379` | Redis server address (required) |
| `REDIS_PASSWORD` | - | Redis password (if required) |
| `KAFKA_ENABLED` | `false` | Enable Kafka connection |
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated list of Kafka brokers |
| `RABBITMQ_ENABLED` | `false` | Enable RabbitMQ connection |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` | RabbitMQ connection string |
| `TYPESENSE_ENABLED` | `false` | Enable Typesense connection (for sessions & access logs) |
| `TYPESENSE_HOST` | `localhost` | Typesense server host |
| `TYPESENSE_PORT` | `8108` | Typesense server port |
| `TYPESENSE_API_KEY` | - | Typesense API key (required if enabled) |

## Troubleshooting

### Templates not found
Ensure paths in `.env` are correct relative to `apps/server/`:
```env
STATIC_DIR=../client/static
TEMPLATES_DIR=../client/templates
```

### Port already in use
Change the port in `.env`:
```env
PORT=3000
```

Or kill the process:
```bash
lsof -ti:8080 | xargs kill -9
```

### CORS errors
Check CORS configuration in `.env`:
```env
CORS_ENABLED=true
CORS_ALLOWED_ORIGINS=*
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.

## License

MIT
