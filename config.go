package dddlinter

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	RuleClosedLayers           = "closed-layers"
	RuleLayerDeps              = "layer-deps"
	RuleStdlibBoundaries       = "stdlib-boundaries"
	RuleAdapterRootContract    = "adapter-root-contracts"
	RuleAppNoOutboundPorts     = "app-no-outbound-ports"
	RuleAppCQRSShape           = "app-cqrs-shape"
	RuleCompositionRoot        = "composition-root"
	RuleAdapterIsolation       = "adapter-isolation"
	RuleDomainIsolation        = "domain-isolation"
	RuleDenyImports            = "deny-imports"
	RuleDomainNoStructTags     = "domain-no-struct-tags"
	RuleAdapterInterfaceGuards = "adapter-interface-guards"
	RuleCQRSStrictCommands     = "cqrs-strict-commands"
	RuleNoDomainDirectEncoding = "no-domain-direct-encoding"
	RuleDomainEncapsulation    = "domain-encapsulation"
	RuleCmdThinEntrypoint      = "cmd-thin-entrypoint"
	RuleLoggingSingleLibrary   = "logging-single-library"
	RulePortNoDomainLogic        = "port-no-domain-logic"
	RulePortJSONTags             = "port-json-tags"
	RuleAppNoUntrackedGoroutines = "app-no-untracked-goroutines"
	RuleNoPanicInAdapters        = "no-panic-in-adapters"
	RuleNoDTONaming              = "no-dto-naming"
	RulePortStaticRoutes         = "port-static-routes"
	RuleDomainDefensiveCopy      = "domain-defensive-copy"
	RuleDomainStructEnums        = "domain-struct-enums"
)

const DefaultLogger = "log/slog"

var knownLoggingLibraries = []string{
	"log/slog",
	"log",
	"github.com/rs/zerolog",
	"go.uber.org/zap",
	"github.com/sirupsen/logrus",
	"github.com/charmbracelet/log",
	"github.com/phuslu/log",
}

var validRuleIDs = []string{
	RuleClosedLayers,
	RuleLayerDeps,
	RuleStdlibBoundaries,
	RuleAdapterRootContract,
	RuleAppNoOutboundPorts,
	RuleAppCQRSShape,
	RuleCompositionRoot,
	RuleAdapterIsolation,
	RuleDomainIsolation,
	RuleDenyImports,
	RuleDomainNoStructTags,
	RuleAdapterInterfaceGuards,
	RuleCQRSStrictCommands,
	RuleNoDomainDirectEncoding,
	RuleDomainEncapsulation,
	RuleCmdThinEntrypoint,
	RuleLoggingSingleLibrary,
	RulePortNoDomainLogic,
	RulePortJSONTags,
	RuleAppNoUntrackedGoroutines,
	RuleNoPanicInAdapters,
	RuleNoDTONaming,
	RulePortStaticRoutes,
	RuleDomainDefensiveCopy,
	RuleDomainStructEnums,
}

type DenyImportRule struct {
	Pkg            string   `yaml:"pkg"`
	OnlyLayers     []string `yaml:"only_layers"`
	ExceptPackages []string `yaml:"except_packages"`
	Message        string   `yaml:"message"`
}

type Config struct {
	Module           string              `yaml:"module"`
	CheckTests       bool                `yaml:"check_tests"`
	Logger           string              `yaml:"logger"`
	DisabledRules    []string            `yaml:"disabled_rules"`
	IgnorePackages   []string            `yaml:"ignore_packages"`
	AllowAdapterDeps map[string][]string `yaml:"allow_adapter_deps"`
	AllowDomainDeps  map[string][]string `yaml:"allow_domain_deps"`
	AllowExternal    map[string][]string `yaml:"allow_external"`
	DenyImports      []DenyImportRule    `yaml:"deny_imports"`
}

func DefaultConfig() Config {
	return Config{
		Logger:           DefaultLogger,
		AllowAdapterDeps: map[string][]string{},
		AllowDomainDeps:  map[string][]string{},
		AllowExternal:    map[string][]string{},
	}
}

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	cfg := DefaultConfig()
	if len(bytes.TrimSpace(data)) == 0 {
		return cfg, nil
	}

	var parsed Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&parsed); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	cfg.Module = strings.TrimSpace(parsed.Module)
	cfg.CheckTests = parsed.CheckTests
	if strings.TrimSpace(parsed.Logger) != "" {
		cfg.Logger = strings.TrimSpace(parsed.Logger)
	}
	cfg.DisabledRules = parsed.DisabledRules
	cfg.IgnorePackages = parsed.IgnorePackages
	if parsed.AllowAdapterDeps != nil {
		cfg.AllowAdapterDeps = parsed.AllowAdapterDeps
	}
	if parsed.AllowDomainDeps != nil {
		cfg.AllowDomainDeps = parsed.AllowDomainDeps
	}
	for layer, prefixes := range parsed.AllowExternal {
		cfg.AllowExternal[layer] = prefixes
	}
	cfg.DenyImports = parsed.DenyImports

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.Logger != "" && !slices.Contains(knownLoggingLibraries, c.Logger) {
		return fmt.Errorf("unknown logger %q", c.Logger)
	}
	for _, id := range c.DisabledRules {
		if !slices.Contains(validRuleIDs, id) {
			return fmt.Errorf("unknown rule id %q", id)
		}
	}
	for layer := range c.AllowExternal {
		if !isValidLayerName(layer) {
			return fmt.Errorf("unknown layer %q in allow_external", layer)
		}
	}
	for i, rule := range c.DenyImports {
		if strings.TrimSpace(rule.Pkg) == "" {
			return fmt.Errorf("deny_imports[%d]: pkg must not be empty", i)
		}
		for _, layer := range rule.OnlyLayers {
			if !isValidLayerName(layer) {
				return fmt.Errorf("deny_imports[%d]: unknown layer %q", i, layer)
			}
		}
	}
	return nil
}

func (c Config) EffectiveLogger() string {
	if strings.TrimSpace(c.Logger) == "" {
		return DefaultLogger
	}
	return strings.TrimSpace(c.Logger)
}

func (c Config) RuleEnabled(id string) bool {
	return !slices.Contains(c.DisabledRules, id)
}

func (c Config) PackageIgnored(pkgRel string) bool {
	for _, pattern := range c.IgnorePackages {
		p := strings.TrimSuffix(filepath.ToSlash(strings.TrimSpace(pattern)), "/")
		if p == "" {
			continue
		}
		if strings.HasSuffix(p, "/**") {
			prefix := strings.TrimSuffix(p, "/**")
			if pkgRel == prefix || strings.HasPrefix(pkgRel, prefix+"/") {
				return true
			}
			continue
		}
		if pkgRel == p || strings.HasPrefix(pkgRel, p+"/") {
			return true
		}
	}
	return false
}

func DiscoverConfig(startDir, stopDir string) (string, bool) {
	dir := filepath.Clean(startDir)
	stop := filepath.Clean(stopDir)
	for {
		for _, name := range []string{".ddd-linter.yml", ".ddd-linter.yaml"} {
			candidate := filepath.Join(dir, name)
			info, err := os.Stat(candidate)
			if err == nil && !info.IsDir() {
				return candidate, true
			}
		}
		if stop != "" && dir == stop {
			return "", false
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}
