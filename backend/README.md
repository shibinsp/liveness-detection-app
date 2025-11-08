# Liveness Detection Backend

Go backend service for liveness detection application using Fiber framework and SQLite database.

## Setup

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Run the server**
   ```bash
   go run main.go
   ```

## Building

```bash
# Build binary
go build -o liveness-backend main.go

# Run binary
./liveness-backend
```

## Database

The database is automatically initialized on first run. Migrations are applied automatically.

### Manual Database Operations

```bash
# Access database
sqlite3 data/liveness.db

# Backup database
sqlite3 data/liveness.db ".backup backup.db"

# View schema
sqlite3 data/liveness.db ".schema"
```

## API Documentation

See main README.md for API endpoint documentation.

## Testing

```bash
go test ./...
```

## Docker

```bash
# Build image
docker build -t liveness-backend .

# Run container
docker run -p 8080:8080 \
  -e JWT_SECRET=your-secret \
  -e DATABASE_PATH=/data/liveness.db \
  -v $(pwd)/data:/data \
  liveness-backend
```

