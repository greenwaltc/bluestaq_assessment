// Openapidoc builds a standalone browser reference from the Team Notes
// OpenAPI contract.
package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// contract contains the parts of the OpenAPI document used by the reference.
// YAML nodes preserve the definitions, examples, and references in each entry.
type contract struct {
	Info struct {
		Title       string
		Version     string
		Description string
	}
	Paths      map[string]map[string]yaml.Node
	Components struct {
		Schemas    map[string]yaml.Node
		Responses  map[string]yaml.Node
		Parameters map[string]yaml.Node
	}
}

// section groups related entries for both the index and the reference body.
type section struct {
	ID      string
	Title   string
	Entries []entry
}

// entry is a linkable endpoint or reusable component.
type entry struct {
	ID          string
	Title       string
	Summary     string
	Description string
	Definition  string
}

// pageTemplate renders the reference without browser-side dependencies.
//
//go:embed reference.html
var pageTemplate string

// main writes the reference built from openapi.yaml.
func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: openapidoc OUTPUT.html")
		os.Exit(2)
	}
	if err := buildReference(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "openapidoc: %v\n", err)
		os.Exit(1)
	}
}

// buildReference writes the generated HTML to output after parsing the contract.
func buildReference(output string) error {
	source, err := os.ReadFile("openapi.yaml")
	if err != nil {
		return err
	}
	var spec contract
	if err := yaml.Unmarshal(source, &spec); err != nil {
		return fmt.Errorf("parse openapi.yaml: %w", err)
	}
	sections, err := referenceSections(spec)
	if err != nil {
		return err
	}
	page, err := template.New("reference").Parse(pageTemplate)
	if err != nil {
		return err
	}
	var html bytes.Buffer
	if err := page.Execute(&html, struct {
		Spec     contract
		Sections []section
	}{spec, sections}); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	return os.WriteFile(output, html.Bytes(), 0o644)
}

// referenceSections groups operations, schemas, errors, and shared parameters.
// Error labels use the HTTP status codes assigned by the operations.
func referenceSections(spec contract) ([]section, error) {
	endpoints := section{ID: "endpoints", Title: "HTTP endpoints"}
	statuses := make(map[string][]string)
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodHead, http.MethodOptions, http.MethodTrace}
	for _, path := range slices.Sorted(maps.Keys(spec.Paths)) {
		item := spec.Paths[path]
		for _, method := range methods {
			node, ok := item[strings.ToLower(method)]
			if !ok {
				continue
			}
			var op struct {
				ID          string `yaml:"operationId"`
				Summary     string
				Description string
				Responses   map[string]struct {
					Ref string `yaml:"$ref"`
				}
			}
			if err := node.Decode(&op); err != nil {
				return nil, fmt.Errorf("read %s %s: %w", method, path, err)
			}
			for status, response := range op.Responses {
				name, ok := strings.CutPrefix(response.Ref, "#/components/responses/")
				if !ok || (!strings.HasPrefix(status, "4") && !strings.HasPrefix(status, "5")) {
					continue
				}
				if !slices.Contains(statuses[name], status) {
					statuses[name] = append(statuses[name], status)
				}
			}
			fields := map[string]yaml.Node{strings.ToLower(method): node}
			if parameters, ok := item["parameters"]; ok {
				fields["parameters"] = parameters
			}
			if op.ID == "" {
				op.ID = strings.ToLower(method) + path
			}
			definition, err := yaml.Marshal(fields)
			if err != nil {
				return nil, err
			}
			endpoints.Entries = append(endpoints.Entries, entry{
				ID: "endpoint-" + op.ID, Title: method + " " + path, Summary: op.Summary,
				Description: op.Description, Definition: string(definition),
			})
		}
	}
	sections := []section{endpoints}
	for _, group := range []struct {
		ID      string
		Title   string
		Entries map[string]yaml.Node
	}{
		{"schemas", "Data schemas", spec.Components.Schemas},
		{"responses", "Standard error responses", spec.Components.Responses},
		{"parameters", "Shared path parameters", spec.Components.Parameters},
	} {
		current := section{ID: group.ID, Title: group.Title}
		for _, name := range slices.Sorted(maps.Keys(group.Entries)) {
			node := group.Entries[name]
			title := name
			if group.ID == "responses" {
				codes := statuses[name]
				if len(codes) == 0 {
					continue
				}
				slices.Sort(codes)
				title = strings.Join(codes, ", ") + " " + name
			}
			definition, err := yaml.Marshal(&node)
			if err != nil {
				return nil, err
			}
			current.Entries = append(current.Entries, entry{
				ID: group.ID + "-" + name, Title: title, Definition: string(definition),
			})
		}
		if group.ID == "responses" {
			slices.SortFunc(current.Entries, func(a, b entry) int {
				return strings.Compare(a.Title, b.Title)
			})
		}
		sections = append(sections, current)
	}
	return sections, nil
}
