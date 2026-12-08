# configdiff

Small Go CLI for comparing two configuration files with readable line output.

```text
go run . config/old.env config/new.env
go run . -json config/old.env config/new.env
go test ./...
```

Lines prefixed with `-` were removed, `+` were added, and two spaces indicate
unchanged content.

Common credentials are masked automatically. JSON output is useful for scripts.

## Development

Run `gofmt -w .`, `go vet ./...`, and `go test ./...` before sending changes.
GitHub Actions runs the same checks for pushes and pull requests.
