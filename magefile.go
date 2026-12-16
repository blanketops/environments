//go:build mage

/*
Copyright 2026 The BlanketOps Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"fmt"
	"os"
	"os/exec"
)

// =============================================================================
// Targets
// =============================================================================

// Build verifies the full package graph compiles. No binary is produced —
// environments is a library, not an application.
func Build() error {
	fmt.Println("🔧 Build check")
	return goCmd("build", "./...")
}

// Vet runs go vet across all packages.
func Vet() error {
	fmt.Println("🔍 Vetting")
	return goCmd("vet", "./...")
}

// Fmt runs goimports across all Go source files, writing changes in-place.
// goimports handles both formatting and import grouping (stdlib / external /
// local in separate blocks — required by .golangci.yml's local-prefixes config).
//
// Install: go install golang.org/x/tools/cmd/goimports@latest
//
// Falls back to plain gofmt if goimports is not on PATH.
func Fmt() error {
	fmt.Println("🖊  Formatting")
	if err := run("goimports", "-w", "-local", "github.com/blanketops/environments", "."); err != nil {
		fmt.Println("⚠️  goimports not found, falling back to gofmt")
		return run("gofmt", "-w", ".")
	}
	return nil
}

// Lint runs golangci-lint against the configured gate (.golangci.yml).
// Install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
func Lint() error {
	fmt.Println("🔎 Linting")
	return run("golangci-lint", "run", "./...")
}

// Test runs the full test suite.
func Test() error {
	fmt.Println("🧪 Testing")
	return goCmd("test", "./...")
}

// Coverage runs tests with a coverage profile and renders HTML to bin/coverage.html.
// Open that file in a browser to see per-file gap analysis.
func Coverage() error {
	fmt.Println("🧪 Coverage")
	os.MkdirAll("bin", 0755)
	if err := goCmd("test", "-coverprofile=bin/coverage.out", "./..."); err != nil {
		return err
	}
	if err := run("go", "tool", "cover", "-func=bin/coverage.out"); err != nil {
		return err
	}
	if err := run("go", "tool", "cover", "-html=bin/coverage.out", "-o", "bin/coverage.html"); err != nil {
		return err
	}
	fmt.Println("✅ Coverage report: bin/coverage.html")
	return nil
}

// Check is the full local gate: fmt → vet → lint → test.
// Run this before pushing — it mirrors what CI validates.
func Check() error {
	if err := Fmt(); err != nil {
		return err
	}
	if err := Vet(); err != nil {
		return err
	}
	if err := Lint(); err != nil {
		return err
	}
	return Test()
}

// Docs generates Go package reference docs into docs/code/ via gomarkdoc.
// Install: go install github.com/princjef/gomarkdoc/cmd/gomarkdoc@latest
func Docs() error {
	fmt.Println("📚 Generating docs")
	return run("gomarkdoc", "--output", "docs/code/{{.Dir}}/README.md", "./...")
}

// Tidy runs go mod tidy to sync go.mod and go.sum with the import graph.
func Tidy() error {
	fmt.Println("🧹 Tidying module")
	return run("go", "mod", "tidy")
}

// Clean removes generated artifacts.
// Stale coverage.out at the repo root (old CI artifact) is also removed.
func Clean() {
	fmt.Println("🧹 Cleaning")
	os.RemoveAll("bin")
	os.Remove("coverage.out")
}

// =============================================================================
// Helpers — not mage targets
// =============================================================================

// run executes cmd with args, wiring stdout and stderr to the terminal.
// All targets call through here — never shell out directly.
func run(cmd string, args ...string) error {
	c := exec.Command(cmd, args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

// goCmd runs a go subcommand, prepending -mod=vendor when a vendor directory
// is present so local builds (no vendor) and CI builds (vendor restored from
// snapshot) both work without separate configuration.
func goCmd(verb string, extra ...string) error {
	args := []string{verb}
	if _, err := os.Stat("vendor"); err == nil {
		args = append(args, "-mod=vendor")
	}
	args = append(args, extra...)
	return run("go", args...)
}
