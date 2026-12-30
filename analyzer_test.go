package dddlinter

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzerClean(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, NewAnalyzer(DefaultConfig()),
		"clean/internal/domain/user",
		"clean/internal/adapter",
		"clean/internal/adapter/config",
		"clean/internal/adapter/sqlite",
		"clean/internal/adapter/sqlite/migrations",
		"clean/internal/common/decorator",
		"clean/internal/app/command",
		"clean/internal/app/query",
		"clean/internal/app/mock",
		"clean/internal/app",
		"clean/internal/port/web",
		"clean/internal/service",
		"clean/cmd/web",
	)
}

func TestAnalyzerViolations(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, NewAnalyzer(DefaultConfig()),
		"violations/internal/architecture",
		"violations/internal/domain/alpha",
		"violations/internal/domain/beta",
		"violations/internal/adapter",
		"violations/internal/adapter/cfg",
		"violations/internal/adapter/broken",
		"violations/internal/common/decorator",
		"violations/internal/app/command",
		"violations/internal/app/query",
		"violations/internal/app/mock",
		"violations/internal/app",
		"violations/internal/port/web",
		"violations/internal/service",
		"violations/cmd/web",
		"violations/cmd/worker",
	)
}

func TestAnalyzerCustomConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.DisabledRules = []string{RuleAdapterInterfaceGuards, RuleDomainEncapsulation}
	cfg.AllowAdapterDeps = map[string][]string{
		"romsource": {"romfetch"},
	}
	cfg.AllowDomainDeps = map[string][]string{
		"alpha": {"beta"},
	}
	cfg.DenyImports = []DenyImportRule{
		{
			Pkg:            "os/exec",
			ExceptPackages: []string{"internal/adapter/poppler"},
			Message:        "no external processes",
		},
	}

	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, NewAnalyzer(cfg),
		"custom/internal/domain/alpha",
		"custom/internal/domain/beta",
		"custom/internal/adapter/romfetch",
		"custom/internal/adapter/romsource",
		"custom/internal/adapter/poppler",
		"custom/internal/adapter/shellbad",
	)
}
