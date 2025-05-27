# weebie

[![Go Version](https://img.shields.io/github/go-mod/go-version/codinomello/weebie-go)](https://go.dev/dl/)
[![License](https://img.shields.io/github/license/codinomello/weebie-go)](LICENSE)

Weebie is a web application for discovering and managing community initiatives. It brings projects, members, and sustainability goals together in a Go application with server-rendered pages.

The project is currently being reorganized. Some imports and build commands still refer to the previous directory structure.

## Stack

- Go and net/http
- Templ for server-rendered HTML
- HTMX and Tailwind CSS for the web interface
- MongoDB for persistence
- Firebase Authentication for account integration

## Requirements

- Go 1.26.3 or later
- MongoDB
- A Firebase project with a service account credentials file
- Templ CLI for regenerating templates

## Configuration

Create a local `.env` file in the repository root and configure:

```env
PORT=8080
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=weebie
FIREBASE_CREDENTIALS=/absolute/path/to/credentials.json
```

Keep the credentials file and `.env` outside version control. The server reads `FIREBASE_CREDENTIALS` as a file path.

## Development

Install the template generator if you need to change `.templ` files:

```sh
go install github.com/a-h/templ/cmd/templ@v0.3.865
```

Generate templates and run checks:

```sh
templ generate
go test ./...
go vet ./...
```

The current entry point is `cmd/server`. Once the ongoing import and build-path migration is complete, start it from the repository root with:

```sh
go run ./cmd/server
```

The Makefile and Docker configuration use the new entry point. The legacy controller imports still need to be reconciled with the current Firebase integration before the application builds.

## Project structure

```text
cmd/server/                Application entry point
internal/auth/             Firebase integration
internal/config/           Configuration and environment loading
internal/controller/       Application controllers
internal/database/         MongoDB connection and indexes
internal/domain/           Domain data types
internal/handler/          HTTP handlers
internal/middleware/       HTTP middleware
internal/repository/       MongoDB repositories
internal/router/          Route registration
internal/web/components/   Templ components
internal/web/pages/        Public and private pages
internal/web/static/       Embedded CSS, JavaScript and images
docs/                      Technical notes
```

Static assets are embedded in the application binary. Run commands from the repository root.

## License

MIT. See [LICENSE](LICENSE).
