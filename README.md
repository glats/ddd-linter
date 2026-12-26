# ddd-linter

Architectural layer linter for Go DDD + CQRS projects following the `app-ddd` structure.

## Rules

- `closed-layers`: every package under `internal/` must belong to a declared layer (`domain`, `adapter`, `adapter/<impl>`, `app`, `app/command`, `app/query`, `port`, `port/<impl>`, `service`, `common`).
- `layer-deps`: enforces strict internal and external import direction across layers (including blocking `adapter/<impl> -> app`, `port -> app/mock`, `service -> adapter/<impl>`, and `cmd -> domain`).
- `stdlib-boundaries`: blocks infrastructure stdlib packages (`database/sql`, `net/http`, `os`, `os/exec`, `io/fs`, `encoding/json`, etc.) from inner layers.
- `adapter-root-contracts`: requires `internal/adapter` root to declare only interfaces.
- `app-no-outbound-ports`: forbids outbound port or repository interfaces in `internal/app` root.
- `app-cqrs-shape`: requires `internal/app` root to contain only `Application` (`Command` and `Query` fields), `Command`, and `Query` handler structs.
- `composition-root`: forbids `cmd/` from calling `internal/app` constructors/functions, building `internal/app` structs, or mutating `*app.Application` fields directly.
- `adapter-isolation`: forbids `internal/adapter/<A>` from importing `internal/adapter/<B>` unless allowed in `.ddd-linter.yml`.
- `domain-isolation`: forbids `internal/domain/<A>` from importing `internal/domain/<B>` unless allowed in `.ddd-linter.yml`.
- `deny-imports`: custom import restrictions configured via `.ddd-linter.yml`.

## Usage

Add as a Go tool in `tools/go.tool.mod`:

```sh
go get -modfile=./tools/go.tool.mod -tool github.com/glats/ddd-linter/cmd/ddd-linter@latest
go tool -modfile=./tools/go.tool.mod ddd-linter ./...
```

Or run standalone:

```sh
ddd-linter ./...
ddd-linter -config .ddd-linter.yml ./...
```

## Configuration (`.ddd-linter.yml`)

```yaml
module: app.ddd
check_tests: false
disabled_rules: []
ignore_packages:
  - internal/architecture
allow_adapter_deps:
  romsource:
    - romfetch
allow_domain_deps:
  moneyreport:
    - expense
allow_external:
  common:
    - github.com/rs/zerolog
deny_imports:
  - pkg: os/exec
    message: "Do not run external programs."
```
