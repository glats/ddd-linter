package dddlinter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultConfig().Validate() = %v", err)
	}
	if cfg.CheckTests {
		t.Fatalf("CheckTests = true, want false")
	}
	if cfg.Logger != DefaultLogger {
		t.Fatalf("Logger = %q, want %q", cfg.Logger, DefaultLogger)
	}
	if len(cfg.AllowExternal) != 0 {
		t.Fatalf("AllowExternal = %v, want empty map", cfg.AllowExternal)
	}
}

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string
		check   func(t *testing.T, cfg Config)
	}{
		{
			name: "valid config merges defaults",
			yaml: `
module: example.com/app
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
    except_packages:
      - internal/adapter/poppler
    message: "no exec"
`,
			check: func(t *testing.T, cfg Config) {
				t.Helper()
				if cfg.Module != "example.com/app" {
					t.Fatalf("Module = %q, want example.com/app", cfg.Module)
				}
				if !cfg.PackageIgnored("internal/architecture") {
					t.Fatalf("expected internal/architecture to be ignored")
				}
				if cfg.Logger != DefaultLogger {
					t.Fatalf("Logger = %q, want %q", cfg.Logger, DefaultLogger)
				}
				if len(cfg.AllowExternal) != 0 {
					t.Fatalf("AllowExternal = %v, want empty map", cfg.AllowExternal)
				}
				if len(cfg.DenyImports) != 1 || cfg.DenyImports[0].Pkg != "os/exec" {
					t.Fatalf("DenyImports = %+v", cfg.DenyImports)
				}
			},
		},
		{
			name: "disabled rules accepts new rule ids",
			yaml: `
disabled_rules:
  - domain-no-struct-tags
  - adapter-interface-guards
  - cqrs-strict-commands
  - no-domain-direct-encoding
  - domain-encapsulation
  - cmd-thin-entrypoint
  - logging-single-library
  - port-no-domain-logic
  - port-json-tags
  - app-no-untracked-goroutines
  - no-panic-in-adapters
`,
			check: func(t *testing.T, cfg Config) {
				t.Helper()
				if cfg.RuleEnabled(RuleDomainNoStructTags) {
					t.Fatalf("expected %s to be disabled", RuleDomainNoStructTags)
				}
				if cfg.RuleEnabled(RuleAdapterInterfaceGuards) {
					t.Fatalf("expected %s to be disabled", RuleAdapterInterfaceGuards)
				}
				if cfg.RuleEnabled(RuleCQRSStrictCommands) {
					t.Fatalf("expected %s to be disabled", RuleCQRSStrictCommands)
				}
				if cfg.RuleEnabled(RuleNoDomainDirectEncoding) {
					t.Fatalf("expected %s to be disabled", RuleNoDomainDirectEncoding)
				}
				if cfg.RuleEnabled(RuleDomainEncapsulation) {
					t.Fatalf("expected %s to be disabled", RuleDomainEncapsulation)
				}
				if cfg.RuleEnabled(RuleCmdThinEntrypoint) {
					t.Fatalf("expected %s to be disabled", RuleCmdThinEntrypoint)
				}
				if cfg.RuleEnabled(RuleLoggingSingleLibrary) {
					t.Fatalf("expected %s to be disabled", RuleLoggingSingleLibrary)
				}
				if cfg.RuleEnabled(RulePortNoDomainLogic) {
					t.Fatalf("expected %s to be disabled", RulePortNoDomainLogic)
				}
				if cfg.RuleEnabled(RulePortJSONTags) {
					t.Fatalf("expected %s to be disabled", RulePortJSONTags)
				}
				if cfg.RuleEnabled(RuleAppNoUntrackedGoroutines) {
					t.Fatalf("expected %s to be disabled", RuleAppNoUntrackedGoroutines)
				}
				if cfg.RuleEnabled(RuleNoPanicInAdapters) {
					t.Fatalf("expected %s to be disabled", RuleNoPanicInAdapters)
				}
			},
		},
		{
			name: "custom logger accepted",
			yaml: "logger: github.com/rs/zerolog\n",
			check: func(t *testing.T, cfg Config) {
				t.Helper()
				if cfg.Logger != "github.com/rs/zerolog" {
					t.Fatalf("Logger = %q, want github.com/rs/zerolog", cfg.Logger)
				}
			},
		},
		{
			name:    "unknown logger rejected",
			yaml:    "logger: bogus\n",
			wantErr: "unknown logger",
		},
		{
			name:    "unknown field rejected",
			yaml:    "unknown_key: true\n",
			wantErr: "field unknown_key not found",
		},
		{
			name:    "unknown rule id rejected",
			yaml:    "disabled_rules:\n  - not-a-rule\n",
			wantErr: "unknown rule id",
		},
		{
			name:    "unknown layer in allow_external rejected",
			yaml:    "allow_external:\n  bogus: [foo]\n",
			wantErr: "unknown layer",
		},
		{
			name:    "empty deny_imports pkg rejected",
			yaml:    "deny_imports:\n  - message: missing pkg\n",
			wantErr: "pkg must not be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".ddd-linter.yml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("LoadConfig() error = %v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadConfig() unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestDiscoverConfig(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "internal", "domain", "user")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, ".ddd-linter.yml")
	if err := os.WriteFile(cfgPath, []byte("module: app.ddd\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, ok := DiscoverConfig(sub, root)
	if !ok || got != cfgPath {
		t.Fatalf("DiscoverConfig() = (%q, %v), want (%q, true)", got, ok, cfgPath)
	}

	other := filepath.Join(root, "other", "nested")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok := DiscoverConfig(other, filepath.Join(root, "other")); ok {
		t.Fatalf("expected DiscoverConfig to stop at stopDir")
	}
}
