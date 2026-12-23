package host

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The product modules whose packages the host links. Hitch and Camp are shared
// infrastructure, not product work.
var inventoryModules = []string{
	"github.com/anaregdesign/flashlight/",
	"github.com/anaregdesign/searchlight/",
	"github.com/anaregdesign/whistle/",
}

type site struct {
	module, file, function, construct string
	count                             int
}

func (s site) key() string {
	return fmt.Sprintf("%s %s %s %s", s.module, s.file, s.function, s.construct)
}

func receiver(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.StarExpr:
		return receiver(v.X)
	case *ast.Ident:
		return v.Name
	case *ast.IndexExpr:
		return receiver(v.X)
	case *ast.IndexListExpr:
		return receiver(v.X)
	}
	return "?"
}

// constructOf names a construct that starts or schedules work without a
// caller: goroutines, timers, tickers and deferred callbacks.
func constructOf(n ast.Node) string {
	switch v := n.(type) {
	case *ast.GoStmt:
		return "go"
	case *ast.CallExpr:
		sel, ok := v.Fun.(*ast.SelectorExpr)
		if !ok {
			return ""
		}
		if id, ok := sel.X.(*ast.Ident); ok {
			switch name := id.Name + "." + sel.Sel.Name; name {
			case "time.NewTicker", "time.NewTimer", "time.AfterFunc", "time.Tick", "context.AfterFunc":
				return name
			}
		}
		if _, lit := firstArg(v).(*ast.FuncLit); lit && sel.Sel.Name == "Go" && len(v.Args) == 1 {
			return ".Go"
		}
	}
	return ""
}

var closureSuffix = regexp.MustCompile(`(\.(func|deferwrap|gowrap|range)\d+)+$`)

// linked lists the functions the linker kept in the real binary. Inlining is
// disabled so a reachable function always keeps its own symbol.
func linked(t *testing.T) map[string]bool {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "carabiner")
	if out, err := exec.Command("go", "build", "-gcflags=all=-l", "-o", binary, "../../cmd/carabiner").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	out, err := exec.Command("go", "tool", "nm", binary).Output()
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if f := strings.Fields(line); len(f) == 3 && (f[1] == "T" || f[1] == "t") {
			name := f[2]
			// Generic instances carry their shape after the first bracket.
			if i := strings.Index(name, "["); i >= 0 {
				name = name[:i]
			}
			symbols[closureSuffix.ReplaceAllString(name, "")] = true
		}
	}
	return symbols
}

func firstArg(c *ast.CallExpr) ast.Expr {
	if len(c.Args) == 0 {
		return nil
	}
	return c.Args[0]
}

// scan lists every construct that can start autonomous work in the non-test
// sources of the linked product packages, with the module versions it read.
func scan(t *testing.T) (map[string]string, []site) {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", "-f",
		`{{if .Module}}{{.Module.Path}} {{.Module.Version}} {{.Module.Dir}} {{.Dir}} {{.ImportPath}} {{join .GoFiles ","}}{{end}}`, "../../cmd/carabiner").Output()
	if err != nil {
		t.Fatal(err)
	}
	symbols := linked(t)
	versions := map[string]string{}
	index := map[string]int{}
	var sites []site
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if len(f) != 6 || !slices.ContainsFunc(inventoryModules, func(p string) bool { return strings.HasPrefix(f[0], p) }) {
			continue
		}
		module, version, root, dir, path := f[0], f[1], f[2], f[3], f[4]
		versions[strings.TrimPrefix(module, "github.com/anaregdesign/")] = version
		for _, name := range strings.Split(f[5], ",") {
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			rel, err := filepath.Rel(root, filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				var function string
				var body ast.Node
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Body == nil {
						continue
					}
					function, body = d.Name.Name, d.Body
					names := []string{path + "." + function}
					if d.Recv != nil && len(d.Recv.List) == 1 {
						r := receiver(d.Recv.List[0].Type)
						function = r + "." + function
						names = []string{path + ".(*" + r + ")." + d.Name.Name, path + "." + r + "." + d.Name.Name, path + ".(*" + r, path + "." + r}
					}
					if !slices.ContainsFunc(names, func(n string) bool { return symbols[n] }) {
						continue
					}
				case *ast.GenDecl:
					function, body = "(package)", d
				default:
					continue
				}
				ast.Inspect(body, func(n ast.Node) bool {
					if construct := constructOf(n); construct != "" {
						s := site{module: strings.TrimPrefix(module, "github.com/anaregdesign/"), file: filepath.ToSlash(rel), function: function, construct: construct, count: 1}
						if i, ok := index[s.key()]; ok {
							sites[i].count++
						} else {
							index[s.key()] = len(sites)
							sites = append(sites, s)
						}
					}
					return true
				})
			}
		}
	}
	return versions, sites
}

// TestAutonomousInventory is the CAR-WORK-01 static audit. Every goroutine,
// timer, ticker and deferred callback in a function the linker kept must be
// classified in testdata/autonomous.txt. Work inside a Camp step or bounded by
// one request is allowed. A private loop is autonomous work outside the worker
// pool and fails until its owner removes it. A clean audit does not prove that
// no work runs: the owning products prove that at their store boundaries.
func TestAutonomousInventory(t *testing.T) {
	file, err := os.Open("testdata/autonomous.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	pins := map[string]string{}
	classes := map[string]string{}
	for scanner := bufio.NewScanner(file); scanner.Scan(); {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if module, version, ok := strings.Cut(strings.TrimPrefix(line, "module "), " "); strings.HasPrefix(line, "module ") && ok {
			pins[module] = version
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 7 {
			t.Fatalf("malformed row %q", line)
		}
		classes[strings.Join(fields[:4], " ")+" "+fields[4]] = fields[5]
	}
	versions, sites := scan(t)
	if !mapsEqual(versions, pins) {
		t.Errorf("classified module versions %v differ from linked versions %v: reclassify every site", pins, versions)
	}
	seen := map[string]bool{}
	for _, s := range sites {
		key := s.key() + " " + fmt.Sprint(s.count)
		class, ok := classes[key]
		switch {
		case !ok:
			t.Errorf("unclassified autonomous site: %s", key)
		case class == "private-loop":
			t.Errorf("autonomous work outside the worker pool: %s", key)
		case !slices.Contains([]string{"step", "request", "standalone"}, class):
			t.Errorf("unknown class %q for %s", class, key)
		}
		seen[key] = true
	}
	for key := range classes {
		if !seen[key] {
			t.Errorf("stale classification: %s", key)
		}
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// TestWriteInventory prints a candidate classification file. It is skipped
// unless INVENTORY is set.
func TestWriteInventory(t *testing.T) {
	if os.Getenv("INVENTORY") == "" {
		t.Skip("set INVENTORY=1 to list sites")
	}
	versions, sites := scan(t)
	for module, version := range versions {
		fmt.Printf("module %s %s\n", module, version)
	}
	for _, s := range sites {
		fmt.Printf("%s %d unclassified -\n", s.key(), s.count)
	}
}
