# ddd-linter

Architectural layer linter for Go DDD + CQRS projects following the `app-ddd` structure.

## Rules

- `closed-layers`: every package under `internal/` must belong to a declared layer (`domain`, `adapter`, `adapter/<impl>`, `app`, `app/command`, `app/query`, `port`, `port/<impl>`, `service`, `common`).
- `layer-deps`: enforces strict internal and external import direction across layers (including blocking `adapter/<impl> -> app`, `port -> app/mock`, `service -> port`, and `cmd -> domain`, while allowing `port -> internal/common/model` for shared pagination/value wrappers).
- `stdlib-boundaries`: blocks infrastructure stdlib packages (`database/sql`, `net/http`, `os`, `os/exec`, `io`, `context`, `encoding/json`, `encoding/gob`, `html/template`, etc.) from inner layers.
- `domain-no-struct-tags`: forbids serialization and persistence struct tags (`json`, `xml`, `yaml`, `toml`, `db`, `sql`, `gorm`, `bson`, `form`, `query`, `header`, `protobuf`) inside `internal/domain`.
- `domain-encapsulation`: requires exported non-error structs in `internal/domain` to keep fields unexported behind constructors, validation, and read-only methods.
- `domain-defensive-copy`: requires exported domain constructors, options, and getters to clone slice/map parameters and fields instead of exposing internal mutable state.
- `domain-struct-enums`: forbids primitive `const`-backed enums in `internal/domain`; use immutable struct enums with `var` values and a `FromString` constructor.
- `no-domain-direct-encoding`: forbids serializing or deserializing `internal/domain` structs directly with `encoding/json` or `encoding/xml`, or embedding them in serialized structs outside `internal/domain`.
- `adapter-root-contracts`: requires `internal/adapter` root to declare only interfaces.
- `adapter-interface-guards`: requires each concrete `internal/adapter/<impl>` package (except `config` and subpackages) to assert at least one `internal/adapter` interface contract (`var _ adapter.<Port> = (*Impl)(nil)`).
- `app-no-outbound-ports`: forbids outbound port or repository interfaces in `internal/app` root.
- `app-cqrs-shape`: requires `internal/app` root to contain only `Application` (`Command` and `Query` fields), `Command`, and `Query` handler structs.
- `cqrs-strict-commands`: requires command handlers in `internal/app` and `internal/app/command` to return only `error` (never entities or DTOs).
- `composition-root`: forbids `cmd/` from calling `internal/app` constructors/functions, building `internal/app` structs, mutating or inspecting `*app.Application` fields directly, or wiring concrete adapters without importing `internal/service`.
- `cmd-thin-entrypoint`: forbids `cmd/` from importing `internal/adapter` or concrete `internal/adapter/<impl>` packages (except `internal/adapter/config`), keeping entrypoints thin and delegating adapter wiring to `internal/service`.
- `logging-single-library`: enforces standardizing on a single logging library across the project (defaults to `log/slog`, e.g. configured via `slog.SetDefault`; configurable via `logger` in `.ddd-linter.yml`).
- `port-no-domain-logic`: forbids `internal/port/...` from calling domain functions, constructing domain types directly, or invoking non-accessor domain methods, keeping ports limited to read-only accessors and domain error checks.
- `port-json-tags`: requires every exported field on JSON-serialized structs in `internal/port/...` to carry an explicit `json:"..."` tag.
- `no-dto-naming`: forbids `*_dto.go` file names and `*DTO` / `*Dto` type suffixes; name transport types and files by role (`responses.go`, `requests.go`, `Response`, `Request`).
- `port-static-routes`: forbids conditional route registration in `internal/port/...` based on nil-checks of `app.Query.*` or `app.Command.*`; mount routes statically and wire all handlers in `internal/service`.
- `app-no-untracked-goroutines`: forbids launching goroutines (`go ...`) inside `internal/app/command` and `internal/app/query` handlers.
- `no-panic-in-adapters`: forbids calling `panic(...)` inside `internal/adapter` and `internal/adapter/<impl>` packages.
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
logger: log/slog
disabled_rules: []
ignore_packages:
  - internal/architecture
allow_adapter_deps:
  romsource:
    - romfetch
allow_domain_deps:
  moneyreport:
    - expense
deny_imports:
  - pkg: os/exec
    message: "Do not run external programs."
```
