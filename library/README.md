# 📚 Library Management System API

A robust RESTful API built with Go and Gin framework for managing a digital library system. This project provides comprehensive endpoints for handling authors, books, and their relationships with clean separation of concerns and proper error handling.

## 🚀 Features

- **Author Management**: Add, retrieve, and manage author information with biographies
- **Book Management**: Complete CRUD operations for books including title, author association, pricing, and stock tracking
- **RESTful API**: Clean, intuitive endpoints following REST principles
- **Database Integration**: PostgreSQL database with proper connection management
- **Error Handling**: Comprehensive error handling with appropriate HTTP status codes
- **Input Validation**: Built-in validation for required fields using Gin binding

## 🛠️ Tech Stack

- **Backend**: Go (Golang) 1.24.5+
- **Web Framework**: Gin
- **Database**: PostgreSQL
- **ORM**: Native SQL with database/sql package
- **Architecture**: Repository pattern with clean separation of concerns

## 📁 Project Structure

```
library/
├── api/
│   ├── handlers/     # HTTP request handlers
│   │   ├── auth_handler.go
│   │   └── book_handler.go
│   ├── models/       # Data structures and validation
│   │   └── library_models.go
│   └── repository/   # Database operations layer
│       ├── authors.go
│       └── books.go
├── config/           # Database configuration
│   └── db.go
├── main.go          # Application entry point
├── go.mod           # Go module dependencies
└── README.md        # This file
```

## 🔌 API Endpoints

| Method | Endpoint | Description | Request Body |
|--------|----------|-------------|--------------|
| `POST` | `/auth` | Add new author | `{"name": "string", "bio": "string", "authors_code": "string"}` |
| `GET` | `/auth` | Retrieve all authors | - |
| `POST` | `/book` | Add new book | `{"title": "string", "author_code": "string", "price": "float", "stock": "int"}` |
| `GET` | `/book` | Retrieve all books | - |
| `GET` | `/authbook` | Get books by author code | `{"author_code": "string"}` |
| `DELETE` | `/authbook/:id` | Delete book by ID | - |
| `PUT` | `/authbook/:id` | Update book by ID | `{"title": "string", "author_code": "string", "price": "float", "stock": "int"}` |

## 🗄️ Database Schema

### Authors Table
| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | SERIAL | PRIMARY KEY, AUTO_INCREMENT | Unique identifier |
| `name` | VARCHAR(255) | NOT NULL | Author's full name |
| `bio` | TEXT | - | Author's biography |
| `authors_code` | VARCHAR(100) | - | Unique author code |

### Books Table
| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | SERIAL | PRIMARY KEY, AUTO_INCREMENT | Unique identifier |
| `title` | VARCHAR(255) | NOT NULL | Book title |
| `author_code` | VARCHAR(100) | NOT NULL | Reference to author |
| `price` | DECIMAL(10,2) | NOT NULL | Book price |
| `stock` | INTEGER | - | Available stock quantity |

## 🚀 Getting Started

### Prerequisites

- Go 1.24.5 or higher
- PostgreSQL database
- Git

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/library-management-api.git
   cd library-management-api
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up PostgreSQL database**
   ```sql
   -- Create database
   CREATE DATABASE library_management;
   
   -- Create Authors table
   CREATE TABLE authors (
       id SERIAL PRIMARY KEY,
       name VARCHAR(255) NOT NULL,
       bio TEXT,
       authors_code VARCHAR(100) NOT NULl DEFAULT CONCAT('AUTH-',LPAD(NEXTVAL('AUTHOR_ID_SERIAL')::TEXT,5,'0'))
   );
   
   -- Create Books table
   CREATE TABLE book (
       id SERIAL PRIMARY KEY,
       title VARCHAR(255) NOT NULL,
       author_code VARCHAR(100) NOT NULL,
       price DECIMAL(10,2) NOT NULL,
       stock INTEGER
   );
   ```

4. **Update database configuration**
   
   Edit `config/db.go` and update the connection string:
   ```go
   conStr := `host=localhost port=5432 user=youruser password=yourpassword dbname=library_management sslmode=disable`
   ```

5. **Run the application**
   ```bash
   go run .
   ```

   The API will be available at `http://localhost:8080`

## 📝 Usage Examples

### Using cURL

#### Add an Author
```bash
curl -X POST http://localhost:8080/auth \
  -H "Content-Type: application/json" \
  -d '{
    "name": "J.K. Rowling",
    "bio": "British author best known for the Harry Potter series",
    "authors_code": "JKR001"
  }'
```

#### Add a Book
```bash
curl -X POST http://localhost:8080/book \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Harry Potter and the Philosopher\'s Stone",
    "author_code": "JKR001",
    "price": 29.99,
    "stock": 100
  }'
```

#### Get All Authors
```bash
curl http://localhost:8080/auth
```

#### Get All Books
```bash
curl http://localhost:8080/book
```

#### Get Books by Author
```bash
curl -X GET http://localhost:8080/authbook \
  -H "Content-Type: application/json" \
  -d '{"author_code": "JKR001"}'
```

#### Update a Book
```bash
curl -X PUT http://localhost:8080/authbook/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Harry Potter and the Philosopher\'s Stone (Updated)",
    "author_code": "JKR001",
    "price": 34.99,
    "stock": 95
  }'
```

#### Delete a Book
```bash
curl -X DELETE http://localhost:8080/authbook/1
```

### Using Postman or Similar Tools

Import these endpoints into your API testing tool:

- **Base URL**: `http://localhost:8080`
- **Headers**: `Content-Type: application/json`

## 🏗️ Architecture

This project follows clean architecture principles:

```
┌─────────────────┐
│   HTTP Layer    │ ← Gin handlers
├─────────────────┤
│  Business Logic │ ← Repository pattern
├─────────────────┤
│  Data Layer     │ ← PostgreSQL + SQL
└─────────────────┘
```

### Layer Responsibilities

- **Handlers Layer** (`api/handlers/`): HTTP request/response handling, input validation
- **Repository Layer** (`api/repository/`): Database operations abstraction, SQL queries
- **Models Layer** (`api/models/`): Data structures, validation rules, JSON tags
- **Config Layer** (`config/`): Database connection management

## 🔧 Development

### Building the Project

```bash
# Build executable
go build .

# Run tests (if you add them)
go test ./...

# Format code
go fmt ./...

# Check for issues
go vet ./...
```

### Project Dependencies

Key dependencies in `go.mod`:
- `github.com/gin-gonic/gin` - Web framework
- `github.com/lib/pq` - PostgreSQL driver
- `database/sql` - Standard library for database operations

## 🐛 Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Check if PostgreSQL is running
   - Verify connection string in `config/db.go`
   - Ensure database and tables exist

2. **Port Already in Use**
   - Change port in `main.go`: `r.Run(":8081")`
   - Or kill process using port 8080

3. **Import Errors**
   - Run `go mod tidy` to resolve dependencies
   - Check Go version compatibility

### Debug Mode

Enable Gin debug mode by setting environment variable:
```bash
export GIN_MODE=debug
go run .
```

## 🧪 Testing

To add tests to your project:

```bash
# Create test file
touch api/handlers/auth_handler_test.go

# Run tests
go test ./api/handlers/
```

## 📦 Deployment

### Build for Production

```bash
# Build for current platform
go build -o library .

# Build for different platforms
GOOS=linux GOARCH=amd64 go build -o library .
GOOS=windows GOARCH=amd64 go build -o library.exe .
```

### Docker (Optional)

Create a `Dockerfile`:
```dockerfile
FROM golang:1.24-alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o library .
EXPOSE 8080
CMD ["./library"]
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go coding standards
- Add tests for new features
- Update documentation
- Use meaningful commit messages

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👨‍💻 Author

**Your Name** - [GitHub Profile](https://github.com/yourusername)

## 🙏 Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin) - Fast HTTP web framework
- [PostgreSQL Driver](https://github.com/lib/pq) - Pure Go PostgreSQL driver
- Go community for excellent documentation and examples

## 📚 Additional Resources

- [Go Documentation](https://golang.org/doc/)
- [Gin Framework Guide](https://gin-gonic.com/docs/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [REST API Design](https://restfulapi.net/)

---

⭐ **Star this repository if you find it helpful!**

**Happy Coding! 🚀** 