package dddlinter

import (
	"go/ast"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = newAnalyzer(nil)

func NewAnalyzer(cfg Config) *analysis.Analyzer {
	copyCfg := cfg
	return newAnalyzer(&copyCfg)
}

func newAnalyzer(fixedCfg *Config) *analysis.Analyzer {
	var configFlag string
	a := &analysis.Analyzer{
		Name: "dddlinter",
		Doc:  "enforces strict DDD and CQRS layer boundaries for Go projects",
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, fixedCfg, configFlag)
		},
	}
	if fixedCfg == nil {
		a.Flags.StringVar(&configFlag, "config", "", "path to .ddd-linter.yml configuration file")
	}
	return a
}

func run(pass *analysis.Pass, fixedCfg *Config, configFlag string) (any, error) {
	if strings.HasSuffix(pass.Pkg.Name(), "_test") {
		return nil, nil
	}

	var cfg Config
	if fixedCfg != nil {
		if err := fixedCfg.Validate(); err != nil {
			return nil, err
		}
		cfg = *fixedCfg
	} else {
		cfg = DefaultConfig()
	}

	modulePath, moduleRoot := ResolveModulePath(pass, cfg)

	if fixedCfg == nil {
		cfgPath := strings.TrimSpace(configFlag)
		if cfgPath == "" && len(pass.Files) > 0 {
			pos := pass.Fset.Position(pass.Files[0].Package)
			if pos.Filename != "" {
				cfgPath, _ = DiscoverConfig(filepath.Dir(pos.Filename), moduleRoot)
			}
		}
		if cfgPath != "" {
			loaded, err := LoadConfig(cfgPath)
			if err != nil {
				return nil, err
			}
			cfg = loaded
			if cfg.Module != "" {
				modulePath = cfg.Module
			}
		}
	}

	pkgRel := RelativePackage(pass.Pkg.Path(), modulePath)
	if cfg.PackageIgnored(pkgRel) {
		return nil, nil
	}

	layer := Classify(pkgRel)
	if layer == LayerAppMock {
		return nil, nil
	}

	files := filterFiles(pass, cfg)
	if len(files) == 0 {
		return nil, nil
	}

	checkClosedLayers(pass, cfg, pkgRel, layer, files)
	checkImportsWithCfg(pass, cfg, modulePath, pkgRel, layer, files)
	checkDomainNoStructTags(pass, cfg, layer, files)
	checkDomainEncapsulation(pass, cfg, layer, files)
	checkDomainDefensiveCopy(pass, cfg, layer, files)
	checkDomainStructEnums(pass, cfg, layer, files)
	checkAdapterRootContracts(pass, cfg, layer, files)
	checkAdapterInterfaceGuards(pass, cfg, modulePath, pkgRel, layer, files)
	checkAppNoOutboundPorts(pass, cfg, layer, files)
	checkAppCQRSShape(pass, cfg, modulePath, layer, files)
	checkCQRSStrictCommands(pass, cfg, layer, files)
	checkNoDomainDirectEncoding(pass, cfg, modulePath, layer, files)
	checkCompositionRoot(pass, cfg, modulePath, pkgRel, layer, files)
	checkPortNoDomainLogic(pass, cfg, modulePath, pkgRel, layer, files)
	checkPortJSONTags(pass, cfg, pkgRel, layer, files)
	checkNoDTONaming(pass, cfg, files)
	checkPortStaticRoutes(pass, cfg, modulePath, pkgRel, layer, files)
	checkAppNoUntrackedGoroutines(pass, cfg, pkgRel, layer, files)
	checkNoPanicInAdapters(pass, cfg, pkgRel, layer, files)

	return nil, nil
}

func filterFiles(pass *analysis.Pass, cfg Config) []*ast.File {
	var out []*ast.File
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		pos := pass.Fset.Position(f.Package)
		if !cfg.CheckTests && strings.HasSuffix(pos.Filename, "_test.go") {
			continue
		}
		out = append(out, f)
	}
	return out
}

func checkImportsWithCfg(pass *analysis.Pass, cfg Config, modulePath, pkgRel string, layer Layer, files []*ast.File) {
	for _, f := range files {
		for _, spec := range f.Imports {
			impPath := strings.Trim(spec.Path.Value, `"`)
			checkDenyImport(pass, cfg, pkgRel, layer, spec, impPath)
			checkLoggingSingleLibrary(pass, cfg, pkgRel, spec, impPath)

			if IsInternalImport(impPath, modulePath) {
				targetRel := RelativePackage(impPath, modulePath)
				targetLayer := Classify(targetRel)
				if cfg.RuleEnabled(RuleLayerDeps) && !layerAllowsInternal(layer, targetLayer, targetRel) {
					fix := layerDepFix(layer, targetLayer, targetRel)
					pass.Reportf(spec.Pos(), "[%s] layer %s cannot import %q (%s); %s",
						RuleLayerDeps, layer, targetRel, targetLayer, fix)
				}
				checkAdapterIsolation(pass, cfg, pkgRel, layer, targetRel, targetLayer, spec)
				checkDomainIsolation(pass, cfg, pkgRel, layer, targetRel, targetLayer, spec)
				checkCmdThinEntrypoint(pass, cfg, pkgRel, layer, targetRel, targetLayer, spec)
				continue
			}

			if IsStdlib(impPath, modulePath) {
				checkStdlibBoundary(pass, cfg, layer, impPath, spec)
				continue
			}

			checkExternalDep(pass, cfg, layer, impPath, spec)
		}
	}
}
