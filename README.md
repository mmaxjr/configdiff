# configdiff

Small Go CLI for comparing two configuration files with readable line output.

```text
go run . config/old.env config/new.env
go test ./...
```

Lines prefixed with `-` were removed, `+` were added, and two spaces indicate
unchanged content.
