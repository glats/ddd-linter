package main

import (
	"github.com/glats/ddd-linter"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(dddlinter.Analyzer)
}
