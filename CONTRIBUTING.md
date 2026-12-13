# Contributing to Veyra

Thank you for your interest in contributing to **Veyra**!

## Guidelines
1. All genuine Veyra code must use the `.vy` extension.
2. Never rename foreign-language code (Go, C, Python, etc.) to `.vy`.
3. Every new compiler feature or standard library function must include unit and integration tests.
4. Run `veyra fmt --check`, `veyra lint`, `veyra test`, and `go test ./...` (inside `bootstrap/`) before submitting a pull request.
5. Keep documentation accurate: clearly separate implemented features from planned ones.

## Development Workflow
```bash
make build
make test
```
