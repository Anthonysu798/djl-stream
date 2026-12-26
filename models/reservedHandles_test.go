package models

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// couldBeUsername leaves out addresses such as robots.txt, which nobody can have
// as a username anyway. That is checked in services/accounts.
var couldBeUsername = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func TestAddressesOfPagesAreReserved(t *testing.T) {
	entries, err := os.ReadDir("../web/pages")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, entry := range entries {
		name, _, _ := strings.Cut(entry.Name(), ".")
		if !couldBeUsername.MatchString(name) || strings.HasPrefix(name, "_") {
			continue
		}
		checked++
		if !IsReservedHandle(name) {
			t.Errorf("web/pages has %s, so it has to be in reservedHandles", entry.Name())
		}
	}
	if checked < 5 {
		t.Errorf("only %d pages were found", checked)
	}
}

func TestAddressesOfRoutesAreReserved(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "../webserver/router/router.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return true
		}
		path, err := strconv.Unquote(literal.Value)
		if err != nil || !strings.HasPrefix(path, "/") {
			return true
		}
		first, _, _ := strings.Cut(path[1:], "/")
		if !couldBeUsername.MatchString(first) {
			return true
		}
		checked++
		if !IsReservedHandle(first) {
			t.Errorf("the router answers %s, so %s has to be in reservedHandles", path, first)
		}
		return true
	})
	if checked < 10 {
		t.Errorf("only %d routes were found", checked)
	}
}

func TestFoldersOfFilesAreReserved(t *testing.T) {
	entries, err := os.ReadDir("../web/public")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if name := entry.Name(); couldBeUsername.MatchString(name) && !IsReservedHandle(name) {
			t.Errorf("web/public has %s, so it has to be in reservedHandles", name)
		}
	}
}

func TestReservedHandlesIgnoreCase(t *testing.T) {
	if !IsReservedHandle("Admin") || !IsReservedHandle("MAIN") || IsReservedHandle("somebody") {
		t.Error("upper and lower case make a difference")
	}
}
