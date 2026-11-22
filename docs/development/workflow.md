# PlantOps Engineering Workflow

## 1. Branch Strategy
- **`main`**: Protected branch. Always releasable. Direct commits and pushes are prohibited.
- **Feature Branches**: `feature/<issue-id>-<short-description>`
- **Bug Fix Branches**: `fix/<issue-id>-<short-description>`
- **Documentation**: `docs/<issue-id>-<short-description>`

## 2. Commit Convention
PlantOps follows **Conventional Commits 1.0.0**:
Format: `<type>(<scope>): <imperative summary>`

Allowed types:
- `feat`: A new user-facing capability or API endpoint
- `fix`: A bug fix
- `refactor`: Code refactoring without behavior changes
- `test`: Adding or modifying tests
- `docs`: Documentation updates
- `build`: Build system or dependency updates
- `ci`: CI pipeline updates

Allowed scopes:
`auth`, `assets`, `downtime`, `workorders`, `scheduling`, `analytics`, `api`, `db`, `ci`, `docs`

Examples:
- `feat(downtime): add downtime event creation endpoint`
- `fix(assets): prevent duplicate asset codes within a facility`
- `test(workorders): cover invalid status transitions`

## 3. Pull Request Requirements
Every PR must include:
1. Completed PR checklist using `.github/pull_request_template.md`.
2. Unit and integration tests for changed behavior.
3. Updated OpenAPI specification when endpoints or schemas change.
4. Passing CI checks: formatting (`gofmt`), static analysis (`go vet`), test suite with race detector (`go test -race`), and SQLC clean diff.
