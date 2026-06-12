# Delivery Notes

This document records the release readiness checks for the api-nav hardening and rebranding work.

## Scope

- Authentication hardening for HTTPS enforcement, trusted proxy handling, and login cookie behavior.
- Rating migration safety for duplicate historical ratings and unique index rebuilds.
- Public HTML sanitization for user-facing ad content.
- Default brand cleanup across templates, configuration, generated API docs, and documentation.
- Project runtime naming unified around `api-nav`.

## Verification

Run these commands before publishing a release:

```bash
# Run all Go tests
go test ./...

# Build the application binary
go build -o /tmp/api-nav ./cmd/server

# Scan for legacy project and third-party defaults
git grep -n -E 'github\.com/ch3nnn/webstack-go|\bwebstack-go\b|\bwebstack\b|ch3nnn|hcnsec|api\.iamhc|UA-77253689-1|swagger\.io|github_com_ch3nnn_webstack-go|storage/webstack-go\.db|\./webstack-go\b|Apple Design' -- ':!docs/DELIVERY.md' ':!.github/workflows/ci.yml' ':!scripts/verify-pages.sh'

# Verify generated Swagger files are current
swag init -g cmd/server/main.go -o ./docs --parseDependency
git diff --exit-code -- docs/docs.go docs/swagger.json docs/swagger.yaml
```

For local page checks, start the service and run:

```bash
# Start the local service
go run ./cmd/server -conf=config/local.yml

# Check key pages from another shell
bash scripts/verify-pages.sh http://127.0.0.1:8000
```

## Database Notes

- Default SQLite database files use `storage/api-nav.db`.
- Local database files under `storage/*.db` are runtime artifacts.
- The rating migration keeps the latest rating for each `(site_id, ip)` pair before rebuilding the unique index.

## Deployment Notes

- Release artifacts should use the `api-nav` project name.
- Docker images should run the `api-nav` binary.
- Keep `security.auth.require_https` disabled for local HTTP development and enable it behind a trusted HTTPS proxy in production.
- Configure `security.auth.trusted_proxies` with the actual load balancer or reverse proxy CIDR ranges used by the deployment.

## Module Path Strategy

The module path is currently `api-nav` for local and private builds. Before publishing as an importable Go module, change it to the final repository path, such as `github.com/your-org/api-nav`, and update imports with `go fmt` plus `go test ./...`.
