# configdiff

Small Go CLI for comparing two configuration files with readable line output.

```text
go run . config/old.env config/new.env
go run . -json config/old.env config/new.env
go run . config/old.yaml config/new.yaml
go run . -json config/old.json config/new.json
go test ./...
```

Lines prefixed with `-` were removed, `+` were added, and two spaces indicate
unchanged content.

JSON and YAML files are compared structurally, so key order does not create a
false change. JSON output reports recursive paths such as `service.port`.
Other file types are compared line by line.

Common credentials are masked automatically. JSON output is useful for scripts.

For JSON and YAML, the structured output includes the changed path and values:

```json
[{"status":"changed","path":"service.port","old":"8080","new":"9090"}]
```

Values under common credential keys are masked in both text and JSON output.

## Development

Run `gofmt -w .`, `go vet ./...`, and `go test ./...` before sending changes.
GitHub Actions runs the same checks for pushes and pull requests.
