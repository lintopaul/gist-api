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

## GitHub Actions (CI/CD)

Two workflows live under `.github/workflows/`:

| Workflow | When it runs | What it does |
|----------|----------------|---------------|
| **CI** (`ci.yml`) | Push and pull requests to `main` or `master` | `gofmt` check, `go vet`, tests with race detector, build `cmd/server` |
| **CD** (`cd.yml`) | Push to `main`/`master`, tags `v*`, or **Run workflow** manually | Builds the Docker image and pushes it to **GitHub Container Registry** (`ghcr.io/<owner>/<repo>`). Optional SSH deploy when you run the workflow by hand. |

### One-time GitHub configuration

1. **Enable Actions**  
   Repository → **Settings** → **Actions** → **General** → allow Actions.

2. **Packages (GHCR)**  
   After the first successful CD run, open **Packages** (or the workflow run summary), find the published image.  
   Set visibility to **Public** if you want pulls without `docker login`.  
   If the package stays **private**, the deploy job logs in with **`GITHUB_TOKEN` + `github.actor`** (no PAT). That works when the image belongs to **this same repository** and the workflow has **`packages: write`** (already set in `cd.yml`).

3. **Branch protection (recommended)**  
   Require the **CI** workflow to pass before merging to `main`.

4. **Optional: `production` environment**  
   Repository → **Settings** → **Environments** → create `production`.  
   You can add required reviewers or protection rules for the deploy job.

### Secrets for optional SSH deploy

Create these in **Settings** → **Secrets and variables** → **Actions** (and optionally scope them to the `production` environment):

| Secret | Purpose |
|--------|---------|
| `DEPLOY_HOST` | Server hostname or IP (e.g. your Mac on the LAN) |
| `DEPLOY_USER` | SSH user (your macOS account or a deploy user) |
| `DEPLOY_SSH_KEY` | Private key (PEM) that can SSH as `DEPLOY_USER` |

**GHCR login on the server (no PAT):** The deploy step uses the workflow’s automatic **`GITHUB_TOKEN`** as the registry password and **`github.actor`** (the GitHub user who started the run) as the registry username—the same pattern as `docker/login-action` in the build job. You do **not** create `GHCR_PULL_USER` or `GHCR_PULL_TOKEN`.

**Limits to be aware of**

- The token only exists for that workflow job; it is **not** a long-lived credential on your Mac (good for security).
- Pull with `GITHUB_TOKEN` is intended for packages **linked to this repo**. If you push the image elsewhere or use a different registry layout, you may need a PAT or a different auth method.
- **`github.actor`** must be an account that is allowed to read the package (for org-owned private packages, membership/permissions still apply).

**Server prerequisites:** Docker installed, your user in the `docker` group (or use root — less ideal).

**Run a deploy:** **Actions** → **CD** → **Run workflow** → enable **Run deploy job**, set **Image tag** if needed (default `main` matches the branch tag produced by Docker metadata for `main`).

### Other deployment targets

If you use **Kubernetes**, **ECS**, **Cloud Run**, or **Fly.io**, keep **CI** and the **docker-build-push** job as-is, then replace the `deploy` job with your provider’s official action or `kubectl`/`helm` steps and the matching secrets.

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