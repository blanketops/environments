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

// run executes a command, wiring stdout and stderr to the terminal.
func run(cmd string, args ...string) error {
	c := exec.Command(cmd, args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

// goCmd builds a go subcommand, prepending -mod=vendor when a vendor
// directory is present so local builds (no vendor) and CI builds (vendor
// restored from snapshot) both work without separate configurations.
func goCmd(verb string, extra ...string) error {
	args := []string{verb}
	if _, err := os.Stat("vendor"); err == nil {
		args = append(args, "-mod=vendor")
	}
	args = append(args, extra...)
	return run("go", args...)
}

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

// Check is the full local gate: vet → lint → test.
// Run this before pushing — it mirrors what CI validates.
func Check() error {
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
