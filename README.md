# Metadata Service

The Metadata Service is responsible for managing movie metadata in the Movie Rating System. This microservice provides CRUD operations for movie information including title, year, director, cast, and other metadata.

## Architecture

This service is part of the [Movie Rating System](https://github.com/movie-rating-system) microservices architecture:

- **metadata-service** - This service (movie metadata management)
- **movie-service** - Aggregates data from metadata and rating services
- **rating-service** - Handles user ratings and reviews
- **shared-components** - Common utilities and Docker configurations

## Features

- Create, read, update, delete movie metadata
- gRPC and HTTP APIs
- Protocol Buffer definitions for type safety
- In-memory storage (can be extended to use databases)

## API

### gRPC API
Defined in `api/metadata.proto`:
- `GetMetadata(id)` - Get movie metadata by ID
- `PutMetadata(metadata)` - Create or update movie metadata

### HTTP API
- `GET /metadata/{id}` - Get movie metadata
- `PUT /metadata/{id}` - Update movie metadata

## Getting Started

### Prerequisites
- Go 1.19 or higher
- Protocol Buffers compiler (protoc)

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/movie-rating-system/metadata-service.git
   cd metadata-service
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Generate Protocol Buffer files (if needed):
   ```bash
   protoc --go_out=. --go_opt=paths=source_relative \
          --go-grpc_out=. --go-grpc_opt=paths=source_relative \
          api/metadata.proto
   ```

### Running the Service

```bash
# Run the service
go run cmd/main.go

# Or build and run
go build -o metadata-service cmd/main.go
./metadata-service
```

The service will start on:
- HTTP API: `http://localhost:8081`
- gRPC API: `localhost:8082`

### Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...
```

### Building

```bash
# Build binary
go build -o metadata-service cmd/main.go

# Build for different platforms
GOOS=linux GOARCH=amd64 go build -o metadata-service-linux cmd/main.go
```

## Docker

```bash
# Build Docker image
docker build -t metadata-service .

# Run with Docker
docker run -p 8081:8081 -p 8082:8082 metadata-service
```

## Configuration

The service can be configured through environment variables:
- `HTTP_PORT` - HTTP server port (default: 8081)
- `GRPC_PORT` - gRPC server port (default: 8082)

## API Examples

### Get Movie Metadata
```bash
curl http://localhost:8081/metadata/1
```

### Update Movie Metadata
```bash
curl -X PUT http://localhost:8081/metadata/1 \
  -H "Content-Type: application/json" \
  -d '{
    "id": "1",
    "title": "The Shawshank Redemption",
    "year": 1994,
    "director": "Frank Darabont"
  }'
```

## Project Structure

```
├── api/                    # Protocol Buffer definitions
│   └── metadata.proto
├── cmd/                    # Application entry points
│   ├── main.go
│   └── sizecompare/
├── gen/                    # Generated Protocol Buffer code
├── internal/               # Internal application code
│   ├── controller/         # Business logic controllers
│   ├── handler/           # HTTP and gRPC handlers
│   └── repository/        # Data access layer
├── model/                 # Data models
├── pkg/                   # Public packages
└── go.mod
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## Related Services

- [Movie Service](https://github.com/movie-rating-system/movie-service)
- [Rating Service](https://github.com/movie-rating-system/rating-service)
- [Shared Components](https://github.com/movie-rating-system/shared-components)

## License

This project is licensed under the MIT License.
