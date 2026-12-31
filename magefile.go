//go:build mage

package main

import (
	"os"
	"path"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
	"github.com/mcandre/mx"
)

// PortBasename labels the artifact basename.
const PortBasename = "octane"

// RepoNamespace identifies the Go namespace for this project.
const RepoNamespace = "github.com/mcandre/octane"

// Default references the default build task.
var Default = Build

// Audit runs security checks.
func Audit() error { return Govulncheck() }

// Build compiles Go projects.
func Build() error { return sh.RunV("go", "build", "./...") }

// Deadcode runs deadcode.
func Deadcode() error { return sh.RunV("deadcode", "./...") }

// Errcheck runs errcheck.
func Errcheck() error { return sh.RunV("errcheck", "-blank") }

// GoFix runs go fix.
func GoFix() error { return sh.RunV("go", "fix", "./...") }

// GoImports runs goimports.
func GoImports() error { return mx.GoImports("-w") }

// GoVet runs default go vet analyzers.
func GoVet() error { return mx.GoVet() }

// Govulncheck runs govulncheck.
func Govulncheck() error { return sh.RunV("govulncheck", "-scan", "package", "./...") }

// Install builds and installs Go applications.
func Install() error { return mx.Install() }

// Lint runs the lint suite.
func Lint() error {
	mg.Deps(Deadcode)
	mg.Deps(GoFix)
	mg.Deps(GoImports)
	mg.Deps(GoVet)
	mg.Deps(Errcheck)
	mg.Deps(Nakedret)
	mg.Deps(Shadow)
	mg.Deps(Staticcheck)
	return nil
}

// Mandoc runs mandoc.
func Mandoc() error {
        html, err := sh.Output("mandoc", "-T", "html", "-O", "style=mandoc.css", path.Join("man", "man1", "octane.1"))

        if err != nil {
                return err
        }

        return os.WriteFile(path.Join("docs", "mandoc", "octane.html"), []byte(html), 0644)
}

// Nakedret runs nakedret.
func Nakedret() error { return mx.Nakedret("-l", "0") }

// Shadow runs go vet with shadow checks enabled.
func Shadow() error { return mx.GoVetShadow() }

// Staticcheck runs staticcheck.
func Staticcheck() error { return sh.RunV("staticcheck", "./...") }

// Test runs a test suite.
func Test() error { return mx.UnitTest() }

// Uninstall deletes installed Go applications.
func Uninstall() error { return mx.Uninstall("octane") }
