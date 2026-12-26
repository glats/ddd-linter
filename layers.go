package dddlinter

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type Layer string

const (
	LayerDomain       Layer = "domain"
	LayerAdapterRoot  Layer = "adapter-root"
	LayerAdapterImpl  Layer = "adapter-impl"
	LayerAppRoot      Layer = "app-root"
	LayerAppCommand   Layer = "app-command"
	LayerAppQuery     Layer = "app-query"
	LayerAppMock      Layer = "app-mock"
	LayerPortRoot     Layer = "port-root"
	LayerPortImpl     Layer = "port-impl"
	LayerService      Layer = "service"
	LayerCommon       Layer = "common"
	LayerCmd          Layer = "cmd"
	LayerOther        Layer = "other"
	LayerUnclassified Layer = "unclassified"
)

var validLayerNames = []string{
	string(LayerDomain),
	string(LayerAdapterRoot),
	string(LayerAdapterImpl),
	string(LayerAppRoot),
	string(LayerAppCommand),
	string(LayerAppQuery),
	string(LayerAppMock),
	string(LayerPortRoot),
	string(LayerPortImpl),
	string(LayerService),
	string(LayerCommon),
	string(LayerCmd),
	string(LayerOther),
}

func isValidLayerName(name string) bool {
	return slices.Contains(validLayerNames, name)
}

func Classify(pkgRel string) Layer {
	p := strings.TrimSuffix(filepath.ToSlash(pkgRel), "/")
	switch {
	case p == "internal/domain" || strings.HasPrefix(p, "internal/domain/"):
		return LayerDomain
	case p == "internal/adapter":
		return LayerAdapterRoot
	case strings.HasPrefix(p, "internal/adapter/"):
		return LayerAdapterImpl
	case p == "internal/app":
		return LayerAppRoot
	case p == "internal/app/command" || strings.HasPrefix(p, "internal/app/command/"):
		return LayerAppCommand
	case p == "internal/app/query" || strings.HasPrefix(p, "internal/app/query/"):
		return LayerAppQuery
	case p == "internal/app/mock" || strings.HasPrefix(p, "internal/app/mock/"):
		return LayerAppMock
	case strings.HasPrefix(p, "internal/app/"):
		return LayerUnclassified
	case p == "internal/port":
		return LayerPortRoot
	case strings.HasPrefix(p, "internal/port/"):
		return LayerPortImpl
	case p == "internal/service" || strings.HasPrefix(p, "internal/service/"):
		return LayerService
	case p == "internal/common" || strings.HasPrefix(p, "internal/common/"):
		return LayerCommon
	case p == "internal" || strings.HasPrefix(p, "internal/"):
		return LayerUnclassified
	case p == "cmd" || strings.HasPrefix(p, "cmd/"):
		return LayerCmd
	default:
		return LayerOther
	}
}

func DomainContext(pkgRel string) string {
	rest := strings.TrimPrefix(pkgRel, "internal/domain/")
	if rest == pkgRel || rest == "" {
		return ""
	}
	ctx, _, _ := strings.Cut(rest, "/")
	return ctx
}

func AdapterName(pkgRel string) string {
	rest := strings.TrimPrefix(pkgRel, "internal/adapter/")
	if rest == pkgRel || rest == "" {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	return name
}

func IsInternalImport(importPath, modulePath string) bool {
	if modulePath == "" {
		return false
	}
	return importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/")
}

func RelativePackage(pkgPath, modulePath string) string {
	if modulePath != "" {
		if pkgPath == modulePath {
			return "."
		}
		if strings.HasPrefix(pkgPath, modulePath+"/") {
			return strings.TrimPrefix(pkgPath, modulePath+"/")
		}
	}
	return pkgPath
}

func IsStdlib(importPath, modulePath string) bool {
	if IsInternalImport(importPath, modulePath) {
		return false
	}
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func ResolveModulePath(pass *analysis.Pass, cfg Config) (modulePath, moduleRoot string) {
	if pass.Module != nil && pass.Module.Path != "" {
		modulePath = pass.Module.Path
	}

	if len(pass.Files) > 0 {
		pos := pass.Fset.Position(pass.Files[0].Package)
		if pos.Filename != "" {
			dir := filepath.Dir(pos.Filename)
			if mod, root := findGoMod(dir); mod != "" && IsInternalImport(pass.Pkg.Path(), mod) {
				if modulePath == "" {
					modulePath = mod
				}
				if moduleRoot == "" {
					moduleRoot = root
				}
			}
		}
	}

	if cfg.Module != "" {
		modulePath = cfg.Module
	}

	if modulePath == "" {
		pkgPath := pass.Pkg.Path()
		for _, marker := range []string{"/internal/", "/cmd/"} {
			if idx := strings.Index(pkgPath, marker); idx > 0 {
				modulePath = pkgPath[:idx]
				break
			}
		}
		if modulePath == "" {
			for _, suffix := range []string{"/internal", "/cmd"} {
				if strings.HasSuffix(pkgPath, suffix) {
					modulePath = strings.TrimSuffix(pkgPath, suffix)
					break
				}
			}
		}
	}

	return modulePath, moduleRoot
}

func findGoMod(startDir string) (modulePath, moduleRoot string) {
	dir := filepath.Clean(startDir)
	for {
		goModPath := filepath.Join(dir, "go.mod")
		if mod := readGoModModule(goModPath); mod != "" {
			return mod, dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}

func readGoModModule(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}
