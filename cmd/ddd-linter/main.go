package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/glats/ddd-linter"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"
)

type diagnostic struct {
	file string
	line int
	col  int
	msg  string
}

func main() {
	os.Exit(runCLI(os.Args[1:]))
}

func runCLI(args []string) int {
	fs := flag.NewFlagSet("ddd-linter", flag.ContinueOnError)
	configPath := fs.String("config", "", "path to .ddd-linter.yml configuration file")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	patterns := fs.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}

	analyzer := dddlinter.Analyzer
	tests := false
	if *configPath != "" {
		cfg, err := dddlinter.LoadConfig(*configPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		analyzer = dddlinter.NewAnalyzer(cfg)
		tests = cfg.CheckTests
	}

	loadCfg := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedImports |
			packages.NeedDeps |
			packages.NeedTypes |
			packages.NeedSyntax |
			packages.NeedTypesInfo |
			packages.NeedModule,
		Tests: tests,
	}

	pkgs, err := packages.Load(loadCfg, patterns...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if packages.PrintErrors(pkgs) > 0 {
		return 1
	}

	seen := map[string]bool{}
	var diags []diagnostic

	for _, pkg := range pkgs {
		if pkg.Types == nil || len(pkg.Syntax) == 0 {
			continue
		}
		var mod *analysis.Module
		if pkg.Module != nil {
			mod = &analysis.Module{
				Path:      pkg.Module.Path,
				Version:   pkg.Module.Version,
				GoVersion: pkg.Module.GoVersion,
			}
		}
		pass := &analysis.Pass{
			Analyzer:     analyzer,
			Fset:         pkg.Fset,
			Files:        pkg.Syntax,
			OtherFiles:   pkg.OtherFiles,
			IgnoredFiles: pkg.IgnoredFiles,
			Pkg:          pkg.Types,
			TypesInfo:    pkg.TypesInfo,
			TypesSizes:   pkg.TypesSizes,
			Module:       mod,
			Report: func(d analysis.Diagnostic) {
				pos := pkg.Fset.Position(d.Pos)
				key := fmt.Sprintf("%s:%d:%d:%s", pos.Filename, pos.Line, pos.Column, d.Message)
				if seen[key] {
					return
				}
				seen[key] = true
				diags = append(diags, diagnostic{
					file: pos.Filename,
					line: pos.Line,
					col:  pos.Column,
					msg:  d.Message,
				})
			},
		}
		if _, err := analyzer.Run(pass); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}

	slices.SortFunc(diags, func(a, b diagnostic) int {
		if a.file != b.file {
			return strings.Compare(a.file, b.file)
		}
		if a.line != b.line {
			return a.line - b.line
		}
		if a.col != b.col {
			return a.col - b.col
		}
		return strings.Compare(a.msg, b.msg)
	})

	for _, d := range diags {
		fmt.Fprintf(os.Stderr, "%s:%d:%d: %s\n", d.file, d.line, d.col, d.msg)
	}
	if len(diags) > 0 {
		return 3
	}
	return 0
}
