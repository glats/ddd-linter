package dddlinter

import "testing"

func TestClassify(t *testing.T) {
	tests := []struct {
		pkg  string
		want Layer
	}{
		{"internal/domain/user", LayerDomain},
		{"internal/adapter", LayerAdapterRoot},
		{"internal/adapter/sqlite", LayerAdapterImpl},
		{"internal/adapter/sqlite/models", LayerAdapterImpl},
		{"internal/app", LayerAppRoot},
		{"internal/app/command", LayerAppCommand},
		{"internal/app/query", LayerAppQuery},
		{"internal/app/mock", LayerAppMock},
		{"internal/app/catalog", LayerUnclassified},
		{"internal/port", LayerPortRoot},
		{"internal/port/web", LayerPortImpl},
		{"internal/service", LayerService},
		{"internal/common/logger", LayerCommon},
		{"internal/architecture", LayerUnclassified},
		{"cmd/web", LayerCmd},
		{"pkg/shared", LayerOther},
	}

	for _, tt := range tests {
		t.Run(tt.pkg, func(t *testing.T) {
			if got := Classify(tt.pkg); got != tt.want {
				t.Fatalf("Classify(%q) = %q, want %q", tt.pkg, got, tt.want)
			}
		})
	}
}

func TestHelpers(t *testing.T) {
	if got := AdapterName("internal/adapter/portalcolmena/portaltest"); got != "portalcolmena" {
		t.Fatalf("AdapterName = %q, want portalcolmena", got)
	}
	if got := DomainContext("internal/domain/expense/sub"); got != "expense" {
		t.Fatalf("DomainContext = %q, want expense", got)
	}
	if !IsStdlib("net/mail", "app.ddd") {
		t.Fatalf("expected net/mail to be stdlib")
	}
	if IsStdlib("app.ddd/internal/domain/user", "app.ddd") {
		t.Fatalf("expected internal import not to be stdlib")
	}
	if IsStdlib("github.com/rs/zerolog", "app.ddd") {
		t.Fatalf("expected github.com/rs/zerolog not to be stdlib")
	}
	if got := RelativePackage("app.ddd/internal/service", "app.ddd"); got != "internal/service" {
		t.Fatalf("RelativePackage = %q, want internal/service", got)
	}
}
