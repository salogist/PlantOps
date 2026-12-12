# Supply-Chain & CI/CD Security Policy

## Automated Gates (`.github/workflows/ci.yml`)
Every Pull Request and push to `main` runs three parallel jobs:
1. **`test`**: `gofmt -s`, `go vet`, `sqlc generate` clean diff check, `goose` migrations against PostgreSQL 15, `go test -race`, and full binary compilation (`api`, `migrate`, `worker`, `seed`).
2. **`frontend`**: `npm ci` + `tsc --noEmit` + `vite build` in `web/`.
3. **`security`**:
   - **`govulncheck ./...`**: Verifies Go dependencies against the official Go vulnerability database.
   - **Trivy Container Scan**: Builds the multi-stage non-root (`UID 10001`) Alpine image and fails on unpatched `HIGH` or `CRITICAL` OS/library CVEs.

## Release Pipeline (`.github/workflows/release.yml`)
Tagging a commit (`git tag v2.0.0 && git push origin v2.0.0`) automatically builds and publishes the container image to `ghcr.io/<owner>/<repo>` and creates a GitHub Release with generated notes.
