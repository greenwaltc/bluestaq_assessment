// Apidoc builds and opens a navigable HTML reference for the Team Notes
// command, including its private types, functions, and methods.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/format"
	"go/parser"
	"go/token"
	"html/template"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// declaration holds a rendered API entry and the anchors for its Go names.
type declaration struct {
	Names     []string
	Signature string
	Doc       template.HTML
}

// reference contains the package overview and the declarations in index order.
type reference struct {
	Overview     template.HTML
	Declarations []declaration
}

// page presents the reference as a standalone HTML file with an index.
var page = template.Must(template.New("api-reference").Parse(`
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Team Notes API · Go documentation</title>
<style>
  :root { color-scheme: light dark; }
  body { max-width: 56rem; margin: 2rem auto; padding: 0 1rem; font: 1rem/1.6 system-ui, sans-serif; }
  a { color: LinkText; }
  pre { overflow: auto; padding: 0.75rem; border: 1px solid GrayText; border-radius: 0.3rem; }
  section { padding-block: 0.5rem; border-top: 1px solid GrayText; }
  nav ul { columns: 14rem; padding-inline-start: 1.5rem; }
  nav li { break-inside: avoid; overflow-wrap: anywhere; }
  h3 { overflow-wrap: anywhere; }
</style>
</head>
<body>
<header><h1>Team Notes API</h1><p>Go reference for <code>cmd/notes</code></p></header>
<main>
{{.Overview}}
<nav aria-labelledby="index">
  <h2 id="index">Declaration index</h2>
  <ul>{{range .Declarations}}{{range .Names}}<li><a href="#{{.}}"><code>{{.}}</code></a></li>{{end}}{{end}}</ul>
</nav>
{{range .Declarations}}
<section>
  {{range .Names}}<span id="{{.}}"></span>{{end}}
  <h3>{{range $i, $name := .Names}}{{if $i}}, {{end}}<code>{{$name}}</code>{{end}}</h3>
  <pre><code>{{.Signature}}</code></pre>
  {{.Doc}}
</section>
{{end}}
<p><a href="#index">Back to the declaration index</a></p>
</main>
</body>
</html>
`))

// main generates the reference from the checkout and opens it in the default
// browser. If opening fails, the generated file remains available.
func main() {
	log.SetFlags(0)
	log.SetPrefix("apidoc: ")
	path, err := buildReference("cmd/notes", ".local/godoc/index.html")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Go API reference: %s\n", path)
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	cmd := exec.Command(opener, path)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("could not open the browser: %v. Open the generated file manually.", err)
	}
}

// buildReference extracts all Go declarations, writes the HTML, and returns
// the absolute output path for the system's browser launcher.
func buildReference(dir, output string) (string, error) {
	fset := token.NewFileSet()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return "", err
	}
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		source, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return "", err
		}
		files = append(files, source)
	}

	pkg, err := doc.NewFromFiles(fset, files, "example.com/team-notes/cmd/notes", doc.AllDecls)
	if err != nil {
		return "", err
	}
	ref, err := renderReference(fset, pkg)
	if err != nil {
		return "", err
	}
	var html bytes.Buffer
	if err := page.Execute(&html, ref); err != nil {
		return "", err
	}

	path, err := filepath.Abs(output)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, html.Bytes(), 0o644)
}

// renderReference formats Go doc comments and code signatures from the
// package. The documentation parser emits escaped HTML for comment text.
func renderReference(fset *token.FileSet, pkg *doc.Package) (reference, error) {
	parser := pkg.Parser()
	printer := pkg.Printer()
	printer.HeadingLevel = 2
	printer.DocLinkURL = func(link *comment.DocLink) string {
		return link.DefaultURL("https://pkg.go.dev")
	}
	html := func(text string) template.HTML {
		return template.HTML(printer.HTML(parser.Parse(text)))
	}

	ref := reference{Overview: html(pkg.Doc)}
	add := func(names []string, decl ast.Decl, text string) error {
		var signature bytes.Buffer
		if err := format.Node(&signature, fset, decl); err != nil {
			return err
		}
		ref.Declarations = append(ref.Declarations, declaration{names, signature.String(), html(text)})
		return nil
	}
	values := append(slices.Clone(pkg.Consts), pkg.Vars...)
	funcs := slices.Clone(pkg.Funcs)
	for _, typ := range pkg.Types {
		if err := add([]string{typ.Name}, typ.Decl, typ.Doc); err != nil {
			return reference{}, err
		}
		values = append(values, typ.Consts...)
		values = append(values, typ.Vars...)
		funcs = append(funcs, typ.Funcs...)
		funcs = append(funcs, typ.Methods...)
	}
	for _, value := range values {
		if err := add(value.Names, value.Decl, value.Doc); err != nil {
			return reference{}, err
		}
	}
	for _, fn := range funcs {
		name := fn.Name
		if fn.Recv != "" {
			name = strings.TrimPrefix(fn.Recv, "*") + "." + name
		}
		if err := add([]string{name}, fn.Decl, fn.Doc); err != nil {
			return reference{}, err
		}
	}
	slices.SortFunc(ref.Declarations, func(a, b declaration) int {
		return strings.Compare(a.Names[0], b.Names[0])
	})
	return ref, nil
}
