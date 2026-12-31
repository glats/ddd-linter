package dddlinter

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func checkClosedLayers(pass *analysis.Pass, cfg Config, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleClosedLayers) || layer != LayerUnclassified || len(files) == 0 {
		return
	}
	pass.Reportf(files[0].Name.Pos(),
		"[%s] package %q under internal/ does not belong to any declared layer; move it into domain, adapter, app/command, app/query, port, service, or common (or ignore it in .ddd-linter.yml)",
		RuleClosedLayers, pkgRel)
}

func layerAllowsInternal(src, dst Layer, targetRel string) bool {
	switch src {
	case LayerDomain:
		return dst == LayerDomain
	case LayerAdapterRoot:
		return dst == LayerDomain
	case LayerAdapterImpl:
		return dst == LayerAdapterRoot || dst == LayerDomain || dst == LayerAdapterImpl
	case LayerAppRoot:
		return dst == LayerAdapterRoot || dst == LayerDomain || dst == LayerAppCommand || dst == LayerAppQuery || dst == LayerCommon
	case LayerAppCommand:
		return dst == LayerAdapterRoot || dst == LayerDomain || dst == LayerAppCommand || dst == LayerCommon
	case LayerAppQuery:
		return dst == LayerAdapterRoot || dst == LayerDomain || dst == LayerAppQuery || dst == LayerCommon
	case LayerPortRoot, LayerPortImpl:
		if dst == LayerCommon && (targetRel == "internal/common/model" || strings.HasPrefix(targetRel, "internal/common/model/")) {
			return true
		}
		return dst == LayerDomain || dst == LayerAppRoot || dst == LayerAppCommand || dst == LayerAppQuery || dst == LayerPortRoot || dst == LayerPortImpl
	case LayerService:
		return dst == LayerAdapterRoot || dst == LayerAdapterImpl || dst == LayerDomain || dst == LayerAppRoot || dst == LayerAppCommand || dst == LayerAppQuery || dst == LayerCommon || dst == LayerService
	case LayerCommon:
		return dst == LayerCommon
	case LayerCmd:
		return dst == LayerAdapterRoot || dst == LayerAdapterImpl || dst == LayerAppRoot || dst == LayerCommon || dst == LayerPortRoot || dst == LayerPortImpl || dst == LayerService || dst == LayerCmd
	default:
		return true
	}
}

func layerDepFix(src, dst Layer, targetRel string) string {
	switch {
	case src == LayerAdapterImpl && (dst == LayerAppRoot || dst == LayerAppCommand || dst == LayerAppQuery):
		return "move the outbound contract interface to internal/adapter and depend on internal/adapter instead of internal/app"
	case (src == LayerPortRoot || src == LayerPortImpl) && dst == LayerAppMock:
		return "internal/app/mock is test-only; production ports must depend on internal/app contracts"
	case (src == LayerPortRoot || src == LayerPortImpl) && (dst == LayerAdapterRoot || dst == LayerAdapterImpl):
		return "route through an application command or query in internal/app instead of importing adapters from a port"
	case src == LayerCmd && dst == LayerDomain:
		return "move domain orchestration behind internal/app and internal/service instead of calling domain types from cmd/"
	case src == LayerCmd && (dst == LayerAppCommand || dst == LayerAppQuery):
		return "assemble handlers in internal/service and pass *app.Application to ports from cmd/"
	case src == LayerDomain:
		return "keep internal/domain pure; invert infrastructure or application dependencies through internal/adapter interfaces"
	case src == LayerAdapterRoot:
		return "keep internal/adapter root limited to contracts referencing internal/domain types"
	default:
		return "move the shared contract or dependency to an allowed layer instead of importing " + targetRel
	}
}

func checkExternalDep(pass *analysis.Pass, cfg Config, layer Layer, impPath string, spec *ast.ImportSpec) {
	if !cfg.RuleEnabled(RuleLayerDeps) {
		return
	}
	if layer == LayerAdapterImpl || layer == LayerCmd || layer == LayerOther || layer == LayerUnclassified {
		return
	}
	for _, prefix := range cfg.AllowExternal[string(layer)] {
		if matchesImportPrefix(impPath, prefix) {
			return
		}
	}
	pass.Reportf(spec.Pos(), "[%s] layer %s cannot import external package %q; move external dependencies to internal/adapter/<impl> or allow it in .ddd-linter.yml",
		RuleLayerDeps, layer, impPath)
}

func checkStdlibBoundary(pass *analysis.Pass, cfg Config, layer Layer, impPath string, spec *ast.ImportSpec) {
	if !cfg.RuleEnabled(RuleStdlibBoundaries) {
		return
	}
	var blocked bool
	switch layer {
	case LayerDomain:
		blocked = matchesStdlibRule(impPath, []string{
			"context", "database/sql", "net/http", "net/rpc", "net/smtp", "os/exec", "io", "embed", "encoding/json", "encoding/xml", "encoding/gob", "html/template", "syscall", "plugin",
		}, []string{"net", "os"})
	case LayerAdapterRoot:
		blocked = matchesStdlibRule(impPath, []string{
			"database/sql", "net/http", "os/exec", "io/fs", "embed", "syscall",
		}, []string{"net", "os"})
	case LayerAppRoot, LayerAppCommand, LayerAppQuery, LayerService:
		blocked = matchesStdlibRule(impPath, []string{
			"database/sql", "net/http", "os/exec", "syscall",
		}, []string{"net", "os"})
	case LayerPortRoot, LayerPortImpl:
		blocked = matchesStdlibRule(impPath, []string{
			"database/sql", "os/exec", "syscall",
		}, nil)
	}
	if !blocked {
		return
	}
	pass.Reportf(spec.Pos(), "[%s] layer %s cannot import stdlib %q; move I/O, transport, or serialization details behind an internal/adapter port",
		RuleStdlibBoundaries, layer, impPath)
}

func matchesStdlibRule(impPath string, prefixes, exact []string) bool {
	if slices.Contains(exact, impPath) {
		return true
	}
	for _, p := range prefixes {
		if matchesImportPrefix(impPath, p) {
			return true
		}
	}
	return false
}

func checkAdapterRootContracts(pass *analysis.Pass, cfg Config, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleAdapterRootContract) || layer != LayerAdapterRoot {
		return
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				pass.Reportf(d.Pos(), "[%s] internal/adapter root cannot declare function %q; move implementations to internal/adapter/<impl>",
					RuleAdapterRootContract, d.Name.Name)
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if _, ok := s.Type.(*ast.InterfaceType); !ok {
							pass.Reportf(s.Pos(), "[%s] internal/adapter root can only declare interfaces; move type %q to internal/domain/<context> or internal/adapter/<impl>",
								RuleAdapterRootContract, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, name := range s.Names {
							pass.Reportf(name.Pos(), "[%s] internal/adapter root cannot declare %s %q; move values or constants to internal/domain/<context> or internal/adapter/<impl>",
								RuleAdapterRootContract, d.Tok, name.Name)
						}
					}
				}
			}
		}
	}
}

func checkAppNoOutboundPorts(pass *analysis.Pass, cfg Config, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleAppNoOutboundPorts) || layer != LayerAppRoot {
		return
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, isIface := ts.Type.(*ast.InterfaceType); isIface {
					pass.Reportf(ts.Pos(), "[%s] interface %q cannot live in internal/app; move outbound port and repository contracts to internal/adapter",
						RuleAppNoOutboundPorts, ts.Name.Name)
				}
			}
		}
	}
}

func checkAppCQRSShape(pass *analysis.Pass, cfg Config, modulePath string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleAppCQRSShape) || layer != LayerAppRoot {
		return
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				pass.Reportf(d.Pos(), "[%s] internal/app root cannot declare function %q; move use-case handlers to internal/app/command or internal/app/query and wiring to internal/service",
					RuleAppCQRSShape, d.Name.Name)
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.ValueSpec:
						for _, name := range s.Names {
							pass.Reportf(name.Pos(), "[%s] internal/app root cannot declare %s %q; keep only Application, Command, and Query structs",
								RuleAppCQRSShape, d.Tok, name.Name)
						}
					case *ast.TypeSpec:
						if _, isIface := s.Type.(*ast.InterfaceType); isIface {
							continue
						}
						switch s.Name.Name {
						case "Application":
							checkApplicationStruct(pass, s)
						case "Command":
							checkHandlerGroupStruct(pass, modulePath, s, "command", modulePath+"/internal/app/command")
						case "Query":
							checkHandlerGroupStruct(pass, modulePath, s, "query", modulePath+"/internal/app/query")
						default:
							pass.Reportf(s.Pos(), "[%s] internal/app root cannot declare type %q; keep only Application, Command, and Query structs",
								RuleAppCQRSShape, s.Name.Name)
						}
					}
				}
			}
		}
	}
}

func checkApplicationStruct(pass *analysis.Pass, ts *ast.TypeSpec) {
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		pass.Reportf(ts.Pos(), "[%s] Application in internal/app must be a struct with only Command and Query fields", RuleAppCQRSShape)
		return
	}
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			pass.Reportf(field.Pos(), "[%s] Application cannot embed fields; expose only Command and Query", RuleAppCQRSShape)
			continue
		}
		for _, name := range field.Names {
			if name.Name != "Command" && name.Name != "Query" {
				pass.Reportf(name.Pos(), "[%s] Application field %q bypasses CQRS; expose use cases only through Application.Command or Application.Query",
					RuleAppCQRSShape, name.Name)
			}
		}
	}
}

func checkHandlerGroupStruct(pass *analysis.Pass, modulePath string, ts *ast.TypeSpec, kind, subPkg string) {
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		pass.Reportf(ts.Pos(), "[%s] %s in internal/app must be a struct of %s handlers", RuleAppCQRSShape, ts.Name.Name, kind)
		return
	}
	decoratorPkg := modulePath + "/internal/common/decorator"
	for _, field := range st.Fields.List {
		t := pass.TypesInfo.TypeOf(field.Type)
		pkgPath := namedTypePackage(t)
		if pkgPath == decoratorPkg || pkgPath == subPkg {
			continue
		}
		pos := field.Pos()
		if len(field.Names) > 0 {
			pos = field.Names[0].Pos()
		}
		pass.Reportf(pos, "[%s] field in app.%s must use a handler type from %s or %s",
			RuleAppCQRSShape, ts.Name.Name, RelativePackage(decoratorPkg, modulePath), RelativePackage(subPkg, modulePath))
	}
}

func checkCompositionRoot(pass *analysis.Pass, cfg Config, modulePath, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleCompositionRoot) || layer != LayerCmd || modulePath == "" {
		return
	}

	var importsConcreteAdapter, importsService bool
	for _, f := range files {
		for _, spec := range f.Imports {
			impPath := strings.Trim(spec.Path.Value, `"`)
			if !IsInternalImport(impPath, modulePath) {
				continue
			}
			targetRel := RelativePackage(impPath, modulePath)
			targetLayer := Classify(targetRel)
			if targetLayer == LayerAdapterImpl && AdapterName(targetRel) != "config" {
				importsConcreteAdapter = true
			}
			if targetLayer == LayerService {
				importsService = true
			}
		}
	}
	if importsConcreteAdapter && !importsService && len(files) > 0 {
		pass.Reportf(files[0].Name.Pos(), "[%s] cmd/ package %q wires concrete adapters without importing internal/service; compose the application through internal/service",
			RuleCompositionRoot, pkgRel)
	}

	appPkg := modulePath + "/internal/app"
	mutatedSelectors := map[*ast.SelectorExpr]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for _, lhs := range assign.Lhs {
				sel, ok := lhs.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				if namedTypePackage(pass.TypesInfo.TypeOf(sel.X)) == appPkg {
					pass.Reportf(lhs.Pos(), "[%s] cmd/ cannot mutate internal/app field %q directly; wire dependencies inside internal/service",
						RuleCompositionRoot, sel.Sel.Name)
					markSelectorChain(mutatedSelectors, sel)
				}
			}
			return true
		})
	}

	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CallExpr:
				sel, ok := node.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				obj := pass.TypesInfo.Uses[sel.Sel]
				fn, ok := obj.(*types.Func)
				if !ok || fn.Pkg() == nil || fn.Pkg().Path() != appPkg {
					return true
				}
				if sig, ok := fn.Type().(*types.Signature); ok && sig.Recv() != nil {
					return true
				}
				pass.Reportf(node.Pos(), "[%s] cmd/ cannot call %s.%s directly; assemble application handlers inside internal/service",
					RuleCompositionRoot, fn.Pkg().Name(), fn.Name())
			case *ast.CompositeLit:
				t := pass.TypesInfo.TypeOf(node)
				if namedTypePackage(t) == appPkg {
					pass.Reportf(node.Pos(), "[%s] cmd/ cannot construct internal/app struct %s directly; assemble it inside internal/service",
						RuleCompositionRoot, types.TypeString(t, nil))
				}
			case *ast.SelectorExpr:
				if mutatedSelectors[node] {
					return true
				}
				obj, ok := pass.TypesInfo.Uses[node.Sel]
				if !ok {
					return true
				}
				if _, isVar := obj.(*types.Var); !isVar {
					return true
				}
				if namedTypePackage(pass.TypesInfo.TypeOf(node.X)) != appPkg {
					return true
				}
				if inner, ok := node.X.(*ast.SelectorExpr); ok && namedTypePackage(pass.TypesInfo.TypeOf(inner.X)) == appPkg {
					return true
				}
				pass.Reportf(node.Pos(), "[%s] cmd/ cannot inspect internal/app field %q directly; pass *app.Application opaquely from internal/service to internal/port",
					RuleCompositionRoot, node.Sel.Name)
			}
			return true
		})
	}
}

func markSelectorChain(seen map[*ast.SelectorExpr]bool, sel *ast.SelectorExpr) {
	for sel != nil {
		seen[sel] = true
		sel, _ = sel.X.(*ast.SelectorExpr)
	}
}

var forbiddenDomainStructTags = []string{
	"json", "xml", "yaml", "toml", "db", "sql", "gorm", "bson", "form", "query", "header", "protobuf",
}

func checkDomainNoStructTags(pass *analysis.Pass, cfg Config, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleDomainNoStructTags) || layer != LayerDomain {
		return
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			st, ok := n.(*ast.StructType)
			if !ok || st.Fields == nil {
				return true
			}
			for _, field := range st.Fields.List {
				if field.Tag == nil {
					continue
				}
				unquoted, err := strconv.Unquote(field.Tag.Value)
				if err != nil {
					continue
				}
				tag := reflect.StructTag(unquoted)
				for _, key := range forbiddenDomainStructTags {
					if _, ok := tag.Lookup(key); ok {
						pass.Reportf(field.Tag.Pos(), "[%s] domain struct field cannot carry %q serialization or persistence tag; map domain types to DTOs in internal/port or internal/adapter",
							RuleDomainNoStructTags, key)
					}
				}
			}
			return true
		})
	}
}

func checkAdapterInterfaceGuards(pass *analysis.Pass, cfg Config, modulePath, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleAdapterInterfaceGuards) || layer != LayerAdapterImpl || modulePath == "" || len(files) == 0 {
		return
	}
	adapterName := AdapterName(pkgRel)
	if adapterName == "" || adapterName == "config" || pkgRel != "internal/adapter/"+adapterName {
		return
	}
	adapterRootPkg := modulePath + "/internal/adapter"
	for _, f := range files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || vs.Type == nil || !hasBlankIdentifier(vs.Names) {
					continue
				}
				t := pass.TypesInfo.TypeOf(vs.Type)
				if named, ok := t.(*types.Named); ok && named.Obj() != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == adapterRootPkg && types.IsInterface(named) {
					return
				}
			}
		}
	}
	pass.Reportf(files[0].Name.Pos(), "[%s] adapter %q must assert at least one internal/adapter contract (e.g. var _ adapter.<Port> = (*Impl)(nil))",
		RuleAdapterInterfaceGuards, adapterName)
}

func hasBlankIdentifier(names []*ast.Ident) bool {
	for _, name := range names {
		if name.Name == "_" {
			return true
		}
	}
	return false
}

var errorType = types.Universe.Lookup("error").Type()

func returnsOnlyError(sig *types.Signature) bool {
	if sig == nil {
		return false
	}
	res := sig.Results()
	return res.Len() == 1 && types.Identical(res.At(0).Type(), errorType)
}

func handleSignature(pass *analysis.Pass, t types.Type) *types.Signature {
	if t == nil {
		return nil
	}
	obj, _, _ := types.LookupFieldOrMethod(t, true, pass.Pkg, "Handle")
	fn, ok := obj.(*types.Func)
	if !ok {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	return sig
}

func checkCQRSStrictCommands(pass *analysis.Pass, cfg Config, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleCQRSStrictCommands) {
		return
	}
	switch layer {
	case LayerAppRoot:
		for _, f := range files {
			for _, decl := range f.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, spec := range gen.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Name.Name != "Command" {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok || st.Fields == nil {
						continue
					}
					for _, field := range st.Fields.List {
						sig := handleSignature(pass, pass.TypesInfo.TypeOf(field.Type))
						if sig == nil || returnsOnlyError(sig) {
							continue
						}
						pos := field.Pos()
						name := ""
						if len(field.Names) > 0 {
							pos = field.Names[0].Pos()
							name = field.Names[0].Name
						}
						pass.Reportf(pos, "[%s] app.Command handler %q must return only error; commands mutate state and never return entities or DTOs (read state via internal/app/query instead)",
							RuleCQRSStrictCommands, name)
					}
				}
			}
		}
	case LayerAppCommand:
		for _, f := range files {
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil || d.Name.Name != "Handle" {
						continue
					}
					obj, ok := pass.TypesInfo.Defs[d.Name].(*types.Func)
					if !ok {
						continue
					}
					sig, _ := obj.Type().(*types.Signature)
					if sig != nil && !returnsOnlyError(sig) {
						pass.Reportf(d.Name.Pos(), "[%s] command handler Handle method must return only error; commands mutate state and never return entities or DTOs (read state via internal/app/query instead)",
							RuleCQRSStrictCommands)
					}
				case *ast.GenDecl:
					if d.Tok != token.TYPE {
						continue
					}
					for _, spec := range d.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						obj, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
						if !ok || !types.IsInterface(obj.Type()) {
							continue
						}
						sig := handleSignature(pass, obj.Type())
						if sig != nil && !returnsOnlyError(sig) {
							pass.Reportf(ts.Name.Pos(), "[%s] command handler type %q must return only error; commands mutate state and never return entities or DTOs (read state via internal/app/query instead)",
								RuleCQRSStrictCommands, ts.Name.Name)
						}
					}
				}
			}
		}
	}
}

var encodingStructTags = []string{"json", "xml", "yaml", "toml"}

func checkNoDomainDirectEncoding(pass *analysis.Pass, cfg Config, modulePath string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleNoDomainDirectEncoding) || modulePath == "" {
		return
	}
	if layer == LayerDomain || layer == LayerOther || layer == LayerUnclassified {
		return
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.StructType:
				if node.Fields == nil {
					return true
				}
				for _, field := range node.Fields.List {
					if field.Tag == nil {
						continue
					}
					unquoted, err := strconv.Unquote(field.Tag.Value)
					if err != nil {
						continue
					}
					tag := reflect.StructTag(unquoted)
					if !hasAnyStructTag(tag, encodingStructTags) {
						continue
					}
					if domainType := findDomainStruct(pass.TypesInfo.TypeOf(field.Type), modulePath, map[types.Type]bool{}); domainType != "" {
						pass.Reportf(field.Pos(), "[%s] serialized struct field cannot embed domain type %s directly; map it to a dedicated DTO or persistence model",
							RuleNoDomainDirectEncoding, domainType)
					}
				}
			case *ast.CallExpr:
				arg, op := encodingCallTargetArg(pass, node)
				if arg == nil {
					return true
				}
				if domainType := findDomainStructInExpr(pass, arg, modulePath); domainType != "" {
					pass.Reportf(node.Pos(), "[%s] %s cannot directly encode or decode domain type %s; map it to a dedicated DTO or persistence model",
						RuleNoDomainDirectEncoding, op, domainType)
				}
			}
			return true
		})
	}
}

func hasAnyStructTag(tag reflect.StructTag, keys []string) bool {
	for _, key := range keys {
		if _, ok := tag.Lookup(key); ok {
			return true
		}
	}
	return false
}

func findDomainStruct(t types.Type, modulePath string, visited map[types.Type]bool) string {
	if t == nil || modulePath == "" {
		return ""
	}
	t = types.Unalias(t)
	if visited[t] {
		return ""
	}
	visited[t] = true

	switch tt := t.(type) {
	case *types.Pointer:
		return findDomainStruct(tt.Elem(), modulePath, visited)
	case *types.Slice:
		return findDomainStruct(tt.Elem(), modulePath, visited)
	case *types.Array:
		return findDomainStruct(tt.Elem(), modulePath, visited)
	case *types.Map:
		if found := findDomainStruct(tt.Key(), modulePath, visited); found != "" {
			return found
		}
		return findDomainStruct(tt.Elem(), modulePath, visited)
	case *types.Named:
		if obj := tt.Obj(); obj != nil && obj.Pkg() != nil {
			pkgPath := obj.Pkg().Path()
			if IsInternalImport(pkgPath, modulePath) && Classify(RelativePackage(pkgPath, modulePath)) == LayerDomain {
				if _, isStruct := tt.Underlying().(*types.Struct); isStruct {
					return obj.Pkg().Name() + "." + obj.Name()
				}
				return ""
			}
		}
		if st, ok := tt.Underlying().(*types.Struct); ok {
			return findDomainStructInStruct(st, modulePath, visited)
		}
		return ""
	case *types.Struct:
		return findDomainStructInStruct(tt, modulePath, visited)
	default:
		return ""
	}
}

func findDomainStructInStruct(st *types.Struct, modulePath string, visited map[types.Type]bool) string {
	for i := range st.NumFields() {
		field := st.Field(i)
		if !field.Exported() {
			continue
		}
		if found := findDomainStruct(field.Type(), modulePath, visited); found != "" {
			return found
		}
	}
	return ""
}

func findDomainStructInExpr(pass *analysis.Pass, expr ast.Expr, modulePath string) string {
	if found := findDomainStruct(pass.TypesInfo.TypeOf(expr), modulePath, map[types.Type]bool{}); found != "" {
		return found
	}
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return ""
	}
	for _, elt := range lit.Elts {
		val := elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			val = kv.Value
		}
		if found := findDomainStruct(pass.TypesInfo.TypeOf(val), modulePath, map[types.Type]bool{}); found != "" {
			return found
		}
	}
	return ""
}

func encodingCallTargetArg(pass *analysis.Pass, call *ast.CallExpr) (ast.Expr, string) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return nil, ""
	}
	pkgPath := fn.Pkg().Path()
	if pkgPath != "encoding/json" && pkgPath != "encoding/xml" {
		return nil, ""
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil {
		return nil, ""
	}
	op := fn.Pkg().Name() + "." + fn.Name()
	if sig.Recv() == nil {
		switch fn.Name() {
		case "Marshal", "MarshalIndent":
			if len(call.Args) >= 1 {
				return call.Args[0], op
			}
		case "Unmarshal":
			if len(call.Args) >= 2 {
				return call.Args[1], op
			}
		}
		return nil, ""
	}
	switch fn.Name() {
	case "Encode", "Decode":
		if len(call.Args) >= 1 {
			return call.Args[0], op
		}
	}
	return nil, ""
}

func checkDomainEncapsulation(pass *analysis.Pass, cfg Config, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleDomainEncapsulation) || layer != LayerDomain {
		return
	}
	errorIface, _ := errorType.Underlying().(*types.Interface)
	for _, f := range files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ast.IsExported(ts.Name.Name) {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok || st.Fields == nil {
					continue
				}
				if errorIface != nil {
					if obj, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName); ok {
						t := obj.Type()
						if types.Implements(t, errorIface) || types.Implements(types.NewPointer(t), errorIface) {
							continue
						}
					}
				}
				exportedCount := 0
				firstExported := ""
				for _, field := range st.Fields.List {
					if len(field.Names) > 0 {
						for _, name := range field.Names {
							if ast.IsExported(name.Name) {
								exportedCount++
								if firstExported == "" {
									firstExported = name.Name
								}
							}
						}
						continue
					}
					if name := embeddedFieldName(field.Type); name != "" && ast.IsExported(name) {
						exportedCount++
						if firstExported == "" {
							firstExported = name
						}
					}
				}
				if exportedCount > 0 {
					pass.Reportf(ts.Name.Pos(), "[%s] exported domain struct %q exposes %d exported field(s) (e.g. %q); keep domain fields unexported and expose constructors, validation, and read-only methods",
						RuleDomainEncapsulation, ts.Name.Name, exportedCount, firstExported)
				}
			}
		}
	}
}

func embeddedFieldName(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		case *ast.SelectorExpr:
			return e.Sel.Name
		default:
			return ""
		}
	}
}

func checkAdapterIsolation(pass *analysis.Pass, cfg Config, pkgRel string, srcLayer Layer, targetRel string, dstLayer Layer, spec *ast.ImportSpec) {
	if !cfg.RuleEnabled(RuleAdapterIsolation) || srcLayer != LayerAdapterImpl || dstLayer != LayerAdapterImpl {
		return
	}
	srcAdapter := AdapterName(pkgRel)
	dstAdapter := AdapterName(targetRel)
	if srcAdapter == "" || dstAdapter == "" || srcAdapter == dstAdapter {
		return
	}
	if slices.Contains(cfg.AllowAdapterDeps[srcAdapter], dstAdapter) {
		return
	}
	if dstAdapter == "config" {
		pass.Reportf(spec.Pos(), "[%s] adapter %q cannot import adapter %q; pass plain configuration values from cmd/ instead of coupling adapters to config",
			RuleAdapterIsolation, srcAdapter, dstAdapter)
		return
	}
	pass.Reportf(spec.Pos(), "[%s] adapter %q cannot import sibling adapter %q; depend on an internal/adapter interface or declare an exception in .ddd-linter.yml",
		RuleAdapterIsolation, srcAdapter, dstAdapter)
}

func checkDomainIsolation(pass *analysis.Pass, cfg Config, pkgRel string, srcLayer Layer, targetRel string, dstLayer Layer, spec *ast.ImportSpec) {
	if !cfg.RuleEnabled(RuleDomainIsolation) || srcLayer != LayerDomain || dstLayer != LayerDomain {
		return
	}
	srcCtx := DomainContext(pkgRel)
	dstCtx := DomainContext(targetRel)
	if srcCtx == "" || dstCtx == "" || srcCtx == dstCtx {
		return
	}
	if slices.Contains(cfg.AllowDomainDeps[srcCtx], dstCtx) {
		return
	}
	pass.Reportf(spec.Pos(), "[%s] domain context %q cannot import sibling domain %q; keep bounded contexts decoupled or declare an exception in .ddd-linter.yml",
		RuleDomainIsolation, srcCtx, dstCtx)
}

func checkCmdThinEntrypoint(pass *analysis.Pass, cfg Config, pkgRel string, srcLayer Layer, targetRel string, dstLayer Layer, spec *ast.ImportSpec) {
	if !cfg.RuleEnabled(RuleCmdThinEntrypoint) || srcLayer != LayerCmd {
		return
	}
	if dstLayer == LayerAdapterRoot || (dstLayer == LayerAdapterImpl && AdapterName(targetRel) != "config") {
		pass.Reportf(spec.Pos(), "[%s] cmd/ package %q cannot import %q; keep cmd/ thin (config, flags, signals, transport) and wire adapters inside internal/service",
			RuleCmdThinEntrypoint, pkgRel, targetRel)
	}
}

func matchLoggingLibrary(impPath string) (string, bool) {
	for _, lib := range knownLoggingLibraries {
		if lib == "log" || lib == "log/slog" {
			if impPath == lib {
				return lib, true
			}
			continue
		}
		if impPath == lib || strings.HasPrefix(impPath, lib+"/") {
			return lib, true
		}
	}
	return "", false
}

func checkLoggingSingleLibrary(pass *analysis.Pass, cfg Config, pkgRel string, spec *ast.ImportSpec, impPath string) {
	if !cfg.RuleEnabled(RuleLoggingSingleLibrary) {
		return
	}
	matched, ok := matchLoggingLibrary(impPath)
	if !ok {
		return
	}
	allowed := cfg.EffectiveLogger()
	if matched == allowed {
		return
	}
	pass.Reportf(spec.Pos(), "[%s] package %q imports logging library %q, but this project standardizes on %q; unify logging on %q (or set logger in .ddd-linter.yml)",
		RuleLoggingSingleLibrary, pkgRel, impPath, allowed, allowed)
}

func implementsError(t types.Type) bool {
	if t == nil {
		return false
	}
	iface, ok := errorType.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	return types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface)
}

func isReadOnlyDomainAccessor(sig *types.Signature) bool {
	if sig == nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	return !types.Identical(sig.Results().At(0).Type(), errorType)
}

func isDomainPackage(pkgPath, modulePath string) bool {
	return pkgPath != "" && IsInternalImport(pkgPath, modulePath) && Classify(RelativePackage(pkgPath, modulePath)) == LayerDomain
}

func checkPortNoDomainLogic(pass *analysis.Pass, cfg Config, modulePath, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RulePortNoDomainLogic) || (layer != LayerPortRoot && layer != LayerPortImpl) || modulePath == "" {
		return
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.SelectorExpr:
				fn, ok := pass.TypesInfo.Uses[node.Sel].(*types.Func)
				if !ok {
					return true
				}
				sig, ok := fn.Type().(*types.Signature)
				if !ok {
					return true
				}
				if sig.Recv() == nil {
					if fn.Pkg() != nil && isDomainPackage(fn.Pkg().Path(), modulePath) {
						pass.Reportf(node.Pos(), "[%s] port package %q cannot call or reference domain function %s.%s; route domain lookups, constructors, and business rules through internal/app",
							RulePortNoDomainLogic, pkgRel, fn.Pkg().Name(), fn.Name())
					}
					return true
				}
				recvPkg := namedTypePackage(sig.Recv().Type())
				if isDomainPackage(recvPkg, modulePath) && !implementsError(sig.Recv().Type()) && !isReadOnlyDomainAccessor(sig) {
					pass.Reportf(node.Pos(), "[%s] port package %q cannot invoke domain behavior %s; keep ports limited to read-only accessors and route business logic through internal/app",
						RulePortNoDomainLogic, pkgRel, fn.Name())
				}
			case *ast.CompositeLit:
				t := pass.TypesInfo.TypeOf(node)
				if isDomainPackage(namedTypePackage(t), modulePath) && !implementsError(t) {
					pass.Reportf(node.Pos(), "[%s] port package %q cannot construct domain type %s directly; pass plain inputs to internal/app commands or queries",
						RulePortNoDomainLogic, pkgRel, types.TypeString(t, nil))
				}
			}
			return true
		})
	}
}

type portStructDecl struct {
	name string
	pos  token.Pos
	st   *ast.StructType
}

func checkPortJSONTags(pass *analysis.Pass, cfg Config, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RulePortJSONTags) || (layer != LayerPortRoot && layer != LayerPortImpl) {
		return
	}

	namedDecls, anonDecls, seeds := indexPortStructs(pass, files)
	forwarders := collectJSONForwarders(pass, files)

	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if arg := jsonCallTargetArg(pass, call); arg != nil {
				collectExprTypes(pass, arg, &seeds)
			}
			if fn := calledFunc(pass, call); fn != nil {
				for _, idx := range forwarders[fn] {
					if idx < len(call.Args) {
						collectExprTypes(pass, call.Args[idx], &seeds)
					}
				}
			}
			return true
		})
	}

	marked := map[token.Pos]portStructDecl{}
	visited := map[types.Type]bool{}
	for _, t := range seeds {
		collectMarkedPortStructs(t, namedDecls, anonDecls, visited, marked)
	}

	decls := make([]portStructDecl, 0, len(marked))
	for _, decl := range marked {
		decls = append(decls, decl)
	}
	slices.SortFunc(decls, func(a, b portStructDecl) int {
		if a.pos < b.pos {
			return -1
		}
		if a.pos > b.pos {
			return 1
		}
		return 0
	})

	for _, decl := range decls {
		missing, firstMissing := missingJSONTagFields(decl.st)
		if missing > 0 {
			pass.Reportf(decl.pos, "[%s] JSON struct %q in port package %q has %d exported field(s) without an explicit json tag (e.g. %q); add explicit json:\"...\" tags to all serialized fields",
				RulePortJSONTags, decl.name, pkgRel, missing, firstMissing)
		}
	}
}

func indexPortStructs(pass *analysis.Pass, files []*ast.File) (map[*types.TypeName]portStructDecl, map[*types.Struct]portStructDecl, []types.Type) {
	namedDecls := map[*types.TypeName]portStructDecl{}
	anonDecls := map[*types.Struct]portStructDecl{}
	ownedByTypeSpec := map[*ast.StructType]bool{}
	var seeds []types.Type

	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return true
			}
			ownedByTypeSpec[st] = true
			obj, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
			if !ok {
				return true
			}
			namedDecls[obj] = portStructDecl{name: ts.Name.Name, pos: ts.Name.Pos(), st: st}
			if structHasAnyJSONTag(st) {
				seeds = append(seeds, obj.Type())
			}
			return true
		})
	}

	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			st, ok := n.(*ast.StructType)
			if !ok || ownedByTypeSpec[st] {
				return true
			}
			t, ok := pass.TypesInfo.TypeOf(st).(*types.Struct)
			if !ok {
				return true
			}
			anonDecls[t] = portStructDecl{name: "anonymous struct", pos: st.Pos(), st: st}
			if structHasAnyJSONTag(st) {
				seeds = append(seeds, t)
			}
			return true
		})
	}

	return namedDecls, anonDecls, seeds
}

func structHasAnyJSONTag(st *ast.StructType) bool {
	if st == nil || st.Fields == nil {
		return false
	}
	for _, field := range st.Fields.List {
		if fieldHasStructTag(field, "json") {
			return true
		}
	}
	return false
}

func fieldHasStructTag(field *ast.Field, key string) bool {
	if field.Tag == nil {
		return false
	}
	unquoted, err := strconv.Unquote(field.Tag.Value)
	if err != nil {
		return false
	}
	_, ok := reflect.StructTag(unquoted).Lookup(key)
	return ok
}

func missingJSONTagFields(st *ast.StructType) (int, string) {
	if st == nil || st.Fields == nil {
		return 0, ""
	}
	missing := 0
	firstMissing := ""
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			continue
		}
		hasTag := fieldHasStructTag(field, "json")
		for _, name := range field.Names {
			if ast.IsExported(name.Name) && !hasTag {
				missing++
				if firstMissing == "" {
					firstMissing = name.Name
				}
			}
		}
	}
	return missing, firstMissing
}

func jsonCallTargetArg(pass *analysis.Pass, call *ast.CallExpr) ast.Expr {
	arg, op := encodingCallTargetArg(pass, call)
	if arg == nil || !strings.HasPrefix(op, "json.") {
		return nil
	}
	return arg
}

func calledFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		fn, _ := pass.TypesInfo.Uses[fun].(*types.Func)
		return fn
	case *ast.SelectorExpr:
		fn, _ := pass.TypesInfo.Uses[fun.Sel].(*types.Func)
		return fn
	default:
		return nil
	}
}

func paramVarFromExpr(pass *analysis.Pass, expr ast.Expr) *types.Var {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.UnaryExpr:
			if e.Op == token.AND {
				expr = e.X
				continue
			}
			return nil
		case *ast.Ident:
			v, _ := pass.TypesInfo.Uses[e].(*types.Var)
			return v
		default:
			return nil
		}
	}
}

func collectJSONForwarders(pass *analysis.Pass, files []*ast.File) map[*types.Func][]int {
	forwarders := map[*types.Func][]int{}
	hasIdx := func(fn *types.Func, idx int) bool {
		return slices.Contains(forwarders[fn], idx)
	}

	type funcParams struct {
		fn     *types.Func
		body   *ast.BlockStmt
		params map[*types.Var]int
	}
	var funcs []funcParams
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			sig, ok := fn.Type().(*types.Signature)
			if !ok || sig.Params().Len() == 0 {
				continue
			}
			paramMap := map[*types.Var]int{}
			for i := range sig.Params().Len() {
				paramMap[sig.Params().At(i)] = i
			}
			funcs = append(funcs, funcParams{fn: fn, body: fd.Body, params: paramMap})
		}
	}

	changed := true
	for changed {
		changed = false
		for _, fp := range funcs {
			ast.Inspect(fp.body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if arg := jsonCallTargetArg(pass, call); arg != nil {
					if v := paramVarFromExpr(pass, arg); v != nil {
						if idx, ok := fp.params[v]; ok && !hasIdx(fp.fn, idx) {
							forwarders[fp.fn] = append(forwarders[fp.fn], idx)
							changed = true
						}
					}
				}
				if callee := calledFunc(pass, call); callee != nil {
					for _, calleeIdx := range forwarders[callee] {
						if calleeIdx < len(call.Args) {
							if v := paramVarFromExpr(pass, call.Args[calleeIdx]); v != nil {
								if idx, ok := fp.params[v]; ok && !hasIdx(fp.fn, idx) {
									forwarders[fp.fn] = append(forwarders[fp.fn], idx)
									changed = true
								}
							}
						}
					}
				}
				return true
			})
		}
	}
	return forwarders
}

func collectExprTypes(pass *analysis.Pass, expr ast.Expr, out *[]types.Type) {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.UnaryExpr:
			if e.Op == token.AND {
				expr = e.X
				continue
			}
			goto doneUnwrap
		default:
			goto doneUnwrap
		}
	}
doneUnwrap:
	if t := pass.TypesInfo.TypeOf(expr); t != nil {
		*out = append(*out, t)
	}
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return
	}
	for _, elt := range lit.Elts {
		val := elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			val = kv.Value
		}
		collectExprTypes(pass, val, out)
	}
}

func collectMarkedPortStructs(t types.Type, namedDecls map[*types.TypeName]portStructDecl, anonDecls map[*types.Struct]portStructDecl, visited map[types.Type]bool, marked map[token.Pos]portStructDecl) {
	if t == nil {
		return
	}
	t = types.Unalias(t)
	if visited[t] {
		return
	}
	visited[t] = true

	switch tt := t.(type) {
	case *types.Pointer:
		collectMarkedPortStructs(tt.Elem(), namedDecls, anonDecls, visited, marked)
	case *types.Slice:
		collectMarkedPortStructs(tt.Elem(), namedDecls, anonDecls, visited, marked)
	case *types.Array:
		collectMarkedPortStructs(tt.Elem(), namedDecls, anonDecls, visited, marked)
	case *types.Map:
		collectMarkedPortStructs(tt.Key(), namedDecls, anonDecls, visited, marked)
		collectMarkedPortStructs(tt.Elem(), namedDecls, anonDecls, visited, marked)
	case *types.Named:
		if decl, ok := namedDecls[tt.Obj()]; ok {
			marked[decl.pos] = decl
		}
		if st, ok := tt.Underlying().(*types.Struct); ok {
			for i := range st.NumFields() {
				f := st.Field(i)
				if f.Exported() || f.Embedded() {
					collectMarkedPortStructs(f.Type(), namedDecls, anonDecls, visited, marked)
				}
			}
		}
	case *types.Struct:
		if decl, ok := anonDecls[tt]; ok {
			marked[decl.pos] = decl
		}
		for i := range tt.NumFields() {
			f := tt.Field(i)
			if f.Exported() || f.Embedded() {
				collectMarkedPortStructs(f.Type(), namedDecls, anonDecls, visited, marked)
			}
		}
	}
}

func checkAppNoUntrackedGoroutines(pass *analysis.Pass, cfg Config, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleAppNoUntrackedGoroutines) || (layer != LayerAppCommand && layer != LayerAppQuery) {
		return
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			goStmt, ok := n.(*ast.GoStmt)
			if !ok {
				return true
			}
			pass.Reportf(goStmt.Pos(), "[%s] %s package %q cannot launch untracked goroutines; run work synchronously or delegate background execution to a managed adapter/worker",
				RuleAppNoUntrackedGoroutines, layer, pkgRel)
			return true
		})
	}
}

func checkNoPanicInAdapters(pass *analysis.Pass, cfg Config, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleNoPanicInAdapters) || (layer != LayerAdapterRoot && layer != LayerAdapterImpl) {
		return
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			ident, ok := call.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			if builtin, ok := pass.TypesInfo.Uses[ident].(*types.Builtin); ok && builtin.Name() == "panic" {
				pass.Reportf(call.Pos(), "[%s] adapter package %q cannot call panic; return an explicit error to the caller instead",
					RuleNoPanicInAdapters, pkgRel)
			}
			return true
		})
	}
}

func checkNoDTONaming(pass *analysis.Pass, cfg Config, files []*ast.File) {
	if !cfg.RuleEnabled(RuleNoDTONaming) {
		return
	}
	for _, f := range files {
		filename := filepath.Base(pass.Fset.Position(f.Package).Filename)
		if strings.HasSuffix(strings.ToLower(filename), "_dto.go") {
			pass.Reportf(f.Name.Pos(), "[%s] file %q uses forbidden _dto suffix; name transport files by role (e.g. responses.go, requests.go, types.go)",
				RuleNoDTONaming, filename)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			if strings.HasSuffix(ts.Name.Name, "DTO") || strings.HasSuffix(ts.Name.Name, "Dto") {
				pass.Reportf(ts.Name.Pos(), "[%s] type %q uses forbidden DTO suffix; name types by role (e.g. Response, Request, Payload)",
					RuleNoDTONaming, ts.Name.Name)
			}
			return true
		})
	}
}

var routeRegistrationMethods = map[string]bool{
	"Handle":        true,
	"HandleFunc":    true,
	"HandlePattern": true,
	"Get":           true,
	"Post":          true,
	"Put":           true,
	"Patch":         true,
	"Delete":        true,
	"Head":          true,
	"Options":       true,
	"Route":         true,
	"Mount":         true,
	"Group":         true,
}

func checkPortStaticRoutes(pass *analysis.Pass, cfg Config, modulePath, pkgRel string, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RulePortStaticRoutes) || (layer != LayerPortRoot && layer != LayerPortImpl) || modulePath == "" {
		return
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			ifStmt, ok := n.(*ast.IfStmt)
			if !ok {
				return true
			}
			hasRoute := containsRouteRegistration(ifStmt.Body) || (ifStmt.Else != nil && containsRouteRegistration(ifStmt.Else))
			if hasRoute && condChecksAppHandler(pass, modulePath, ifStmt.Cond) {
				pass.Reportf(ifStmt.Pos(), "[%s] port package %q conditionally registers routes based on application handler availability; mount routes statically and wire all handlers in internal/service",
					RulePortStaticRoutes, pkgRel)
			}
			return true
		})
	}
}

func containsRouteRegistration(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if ok && routeRegistrationMethods[sel.Sel.Name] {
			found = true
			return false
		}
		return true
	})
	return found
}

func condChecksAppHandler(pass *analysis.Pass, modulePath string, cond ast.Expr) bool {
	appPkg := modulePath + "/internal/app"
	appQueryPkg := modulePath + "/internal/app/query"
	appCommandPkg := modulePath + "/internal/app/command"
	decoratorPkg := modulePath + "/internal/common/decorator"

	matched := false
	ast.Inspect(cond, func(n ast.Node) bool {
		if matched {
			return false
		}
		var expr ast.Expr
		switch v := n.(type) {
		case *ast.SelectorExpr:
			expr = v
		case *ast.Ident:
			expr = v
		default:
			return true
		}
		pkgPath := namedTypePackage(pass.TypesInfo.TypeOf(expr))
		if pkgPath == appPkg || pkgPath == appQueryPkg || pkgPath == appCommandPkg || pkgPath == decoratorPkg {
			matched = true
			return false
		}
		return true
	})
	return matched
}

func checkDomainDefensiveCopy(pass *analysis.Pass, cfg Config, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleDomainDefensiveCopy) || layer != LayerDomain {
		return
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || !fd.Name.IsExported() || fd.Body == nil {
				continue
			}

			var recvObj types.Object
			if fd.Recv != nil && len(fd.Recv.List) > 0 && len(fd.Recv.List[0].Names) > 0 {
				recvObj = pass.TypesInfo.Defs[fd.Recv.List[0].Names[0]]
			}
			if recvObj != nil {
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					ret, ok := n.(*ast.ReturnStmt)
					if !ok {
						return true
					}
					for _, res := range ret.Results {
						sel, ok := res.(*ast.SelectorExpr)
						if !ok {
							continue
						}
						ident, ok := sel.X.(*ast.Ident)
						if !ok || pass.TypesInfo.Uses[ident] != recvObj {
							continue
						}
						if isSliceOrMap(pass.TypesInfo.TypeOf(sel)) {
							pass.Reportf(sel.Pos(), "[%s] domain getter %q returns internal slice/map field %q without a defensive copy; return slices.Clone/maps.Clone or a copy",
								RuleDomainDefensiveCopy, fd.Name.Name, sel.Sel.Name)
						}
					}
					return true
				})
			}

			paramVars := map[*types.Var]bool{}
			if fd.Type.Params != nil {
				for _, field := range fd.Type.Params.List {
					for _, name := range field.Names {
						if obj, ok := pass.TypesInfo.Defs[name].(*types.Var); ok && isSliceOrMap(obj.Type()) {
							paramVars[obj] = true
						}
					}
				}
			}
			if len(paramVars) > 0 {
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					switch node := n.(type) {
					case *ast.CompositeLit:
						if !isStructType(pass.TypesInfo.TypeOf(node)) {
							return true
						}
						for _, elt := range node.Elts {
							kv, ok := elt.(*ast.KeyValueExpr)
							if !ok {
								continue
							}
							ident, ok := kv.Value.(*ast.Ident)
							if !ok {
								continue
							}
							if v, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok && paramVars[v] {
								pass.Reportf(kv.Value.Pos(), "[%s] domain function %q stores caller slice/map parameter %q directly without a defensive copy; clone it with slices.Clone/maps.Clone",
									RuleDomainDefensiveCopy, fd.Name.Name, ident.Name)
							}
						}
					case *ast.AssignStmt:
						if node.Tok != token.ASSIGN || len(node.Lhs) != len(node.Rhs) {
							return true
						}
						for i, lhs := range node.Lhs {
							if _, ok := lhs.(*ast.SelectorExpr); !ok {
								continue
							}
							ident, ok := node.Rhs[i].(*ast.Ident)
							if !ok {
								continue
							}
							if v, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok && paramVars[v] {
								pass.Reportf(node.Rhs[i].Pos(), "[%s] domain function %q stores caller slice/map parameter %q directly without a defensive copy; clone it with slices.Clone/maps.Clone",
									RuleDomainDefensiveCopy, fd.Name.Name, ident.Name)
							}
						}
					}
					return true
				})
			}
		}
	}
}

func isSliceOrMap(t types.Type) bool {
	if t == nil {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Slice, *types.Map:
		return true
	default:
		return false
	}
}

func isStructType(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

type enumTypeDecl struct {
	pos        token.Pos
	name       string
	underlying string
	flagged    bool
}

func checkDomainStructEnums(pass *analysis.Pass, cfg Config, layer Layer, files []*ast.File) {
	if !cfg.RuleEnabled(RuleDomainStructEnums) || layer != LayerDomain {
		return
	}
	primitiveTypes := map[*types.TypeName]*enumTypeDecl{}
	var ordered []*enumTypeDecl

	for _, f := range files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				tn, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
				if !ok {
					continue
				}
				basic, ok := tn.Type().Underlying().(*types.Basic)
				if !ok || basic.Info()&(types.IsString|types.IsInteger) == 0 {
					continue
				}
				entry := &enumTypeDecl{pos: ts.Name.Pos(), name: ts.Name.Name, underlying: basic.Name()}
				primitiveTypes[tn] = entry
				ordered = append(ordered, entry)
			}
		}
	}

	if len(primitiveTypes) == 0 {
		return
	}

	for _, f := range files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					obj := pass.TypesInfo.Defs[name]
					if obj == nil {
						continue
					}
					named, ok := obj.Type().(*types.Named)
					if !ok {
						continue
					}
					if entry, exists := primitiveTypes[named.Obj()]; exists {
						entry.flagged = true
					}
				}
			}
		}
	}

	for _, entry := range ordered {
		if !entry.flagged {
			continue
		}
		pass.Reportf(entry.pos, "[%s] type %q defines an enum over primitive type %s; use an immutable struct enum (type %s struct { slug string }) with var values and a FromString constructor",
			RuleDomainStructEnums, entry.name, entry.underlying, entry.name)
	}
}

func checkDenyImport(pass *analysis.Pass, cfg Config, pkgRel string, layer Layer, spec *ast.ImportSpec, impPath string) {
	if !cfg.RuleEnabled(RuleDenyImports) {
		return
	}
	for _, rule := range cfg.DenyImports {
		if !matchesImportPrefix(impPath, rule.Pkg) {
			continue
		}
		if len(rule.OnlyLayers) > 0 && !slices.Contains(rule.OnlyLayers, string(layer)) {
			continue
		}
		if packageMatchesAny(pkgRel, rule.ExceptPackages) {
			continue
		}
		msg := strings.TrimSpace(rule.Message)
		if msg == "" {
			msg = "import " + impPath + " is denied by .ddd-linter.yml"
		}
		pass.Reportf(spec.Pos(), "[%s] %s", RuleDenyImports, msg)
	}
}

func packageMatchesAny(pkgRel string, patterns []string) bool {
	for _, p := range patterns {
		if matchesImportPrefix(pkgRel, strings.TrimSuffix(p, "/")) {
			return true
		}
	}
	return false
}

func matchesImportPrefix(impPath, prefix string) bool {
	p := strings.TrimSpace(prefix)
	if p == "" {
		return false
	}
	if strings.HasSuffix(p, "$") {
		return impPath == strings.TrimSuffix(p, "$")
	}
	return impPath == p || strings.HasPrefix(impPath, p+"/")
}

func namedTypePackage(t types.Type) string {
	for t != nil {
		switch tt := t.(type) {
		case *types.Pointer:
			t = tt.Elem()
		case *types.Named:
			if obj := tt.Obj(); obj != nil && obj.Pkg() != nil {
				return obj.Pkg().Path()
			}
			return ""
		default:
			return ""
		}
	}
	return ""
}
