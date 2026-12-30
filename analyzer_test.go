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

func TestMatchLoggingLibrary(t *testing.T) {
	tests := []struct {
		imp     string
		want    string
		matched bool
	}{
		{imp: "log/slog", want: "log/slog", matched: true},
		{imp: "log", want: "log", matched: true},
		{imp: "github.com/rs/zerolog", want: "github.com/rs/zerolog", matched: true},
		{imp: "github.com/rs/zerolog/log", want: "github.com/rs/zerolog", matched: true},
		{imp: "go.uber.org/zap", want: "go.uber.org/zap", matched: true},
		{imp: "go.uber.org/zap/zapcore", want: "go.uber.org/zap", matched: true},
		{imp: "github.com/sirupsen/logrus", want: "github.com/sirupsen/logrus", matched: true},
		{imp: "github.com/charmbracelet/log", want: "github.com/charmbracelet/log", matched: true},
		{imp: "github.com/phuslu/log", want: "github.com/phuslu/log", matched: true},
		{imp: "log/syslog", matched: false},
		{imp: "fmt", matched: false},
		{imp: "net/http", matched: false},
		{imp: "example.com/myapp/internal/common/logger", matched: false},
	}

	for _, tt := range tests {
		got, ok := matchLoggingLibrary(tt.imp)
		if ok != tt.matched || got != tt.want {
			t.Errorf("matchLoggingLibrary(%q) = (%q, %v), want (%q, %v)", tt.imp, got, ok, tt.want, tt.matched)
		}
	}
}
