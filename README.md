# Gist API (Go + Gin)

Small REST API that fetches public gists for a GitHub user.

## Features
- Fetches a user's public gists from GitHub
- Supports pagination via `page` query param
- Uses in-memory TTL cache to reduce repeated upstream calls
- Emits structured `zap` logs for request flow and GitHub calls
- Includes a Docker image and Make targets for common tasks

## Requirements
- Go 1.25+
- Docker (optional, for container run)

## Local development
```bash
make run
```

The server listens on `http://localhost:8080`.

## Tests
```bash
make test
```

## Formatting
```bash
make fmt
```

## Docker
Build and run:
```bash
make docker-build
make docker-run
```

## API
### `GET /:user?page=1`

Query params:
- `page` (optional): positive integer, defaults to `1`

Example:
```text
http://localhost:8080/octocat?page=1
```

Example success response:
```json
{
  "user": "octocat",
  "page": 1,
  "gists": [
    {
      "id": "aa5a315d61ae9438b18d",
      "url": "https://gist.github.com/octocat/aa5a315d61ae9438b18d",
      "files": 2
    }
  ]
}
```