// resourcegen writes every layer of each resource the spec marks with x-resource: the entity, the
// access policy, the repository and its Firestore adapter, the handlers, the frontend's API calls,
// pages and routes, the Worker's resource list, the Firestore indexes and the README's architecture
// diagram (docs/decisions/0002-api-contract.md).
//
// Usage: go run ./internal/resourcegen <openapi.yaml> <repository root>
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/getkin/kin-openapi/openapi3"
	"golang.org/x/tools/imports"
	"gopkg.in/yaml.v3"
)

//go:embed templates/*.tmpl
var templates embed.FS

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: resourcegen <openapi.yaml> <repository root>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "resourcegen:", err)
		os.Exit(1)
	}
}

func run(specPath, root string) error {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return err
	}
	spec, err := openapi3.NewLoader().LoadFromData(raw)
	if err != nil {
		return err
	}
	order, err := propertyOrder(raw)
	if err != nil {
		return err
	}
	model, err := buildModel(spec, order)
	if err != nil {
		return err
	}
	files, err := render(model)
	if err != nil {
		return err
	}
	if files["README.md"], err = readmeWithDiagram(root, model); err != nil {
		return err
	}
	return write(root, files)
}

const (
	backend  = "services/backend/internal/"
	frontend = "services/frontend/src/gen/"
	pages    = frontend + "pages/"
)

// render returns every generated file, keyed by its path from the repository root.
func render(model *Model) (map[string][]byte, error) {
	files := map[string][]byte{}
	goFiles := map[string]string{
		backend + "entity/resources_gen.go":               "entity.go.tmpl",
		backend + "repository/resources_gen.go":           "repository.go.tmpl",
		backend + "repository/firestore/resources_gen.go": "firestore.go.tmpl",
		backend + "service/resources_gen.go":              "service.go.tmpl",
	}
	for path, name := range goFiles {
		out, err := execute(name, "{{", "}}", model)
		if err != nil {
			return nil, err
		}
		formatted, err := imports.Process(path, out, nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w\n%s", path, err, out)
		}
		files[path] = formatted
	}

	for path, name := range map[string]string{
		frontend + "resources.ts":        "resources.ts.tmpl",
		frontend + "routes.tsx":          "routes.tsx.tmpl",
		frontend + "worker-resources.js": "worker-resources.js.tmpl",
	} {
		out, err := execute(name, "[[", "]]", model)
		if err != nil {
			return nil, err
		}
		files[path] = out
	}
	for _, r := range model.Resources {
		for _, page := range []string{"Feed", "View", "Editor"} {
			out, err := execute(page+".tsx.tmpl", "[[", "]]", r)
			if err != nil {
				return nil, err
			}
			files[pages+r.Name+page+".tsx"] = out
		}
	}

	indexes, err := firestoreIndexes(model)
	if err != nil {
		return nil, err
	}
	files["infrastructure/env/firestore_indexes.auto.tfvars.json"] = indexes
	return files, nil
}

func execute(name, left, right string, data any) ([]byte, error) {
	tmpl, err := template.New(name).Delims(left, right).Funcs(funcs).ParseFS(templates, "templates/"+name)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

var funcs = template.FuncMap{
	"lowerFirst": lowerFirst,
	"tsStrings": func(e *Enum) string {
		quoted := make([]string, len(e.Values))
		for i, v := range e.Values {
			quoted[i] = "'" + v.Wire + "'"
		}
		return "[" + strings.Join(quoted, ", ") + "]"
	},
	"upperFirst": upperFirst,
	"access": func(access string) string {
		if access == "public" {
			return "AccessPublic"
		}
		return "AccessOwner"
	},
	"enumGo": func(e *Enum, wire string) string {
		for _, v := range e.Values {
			if v.Wire == wire {
				return v.Go
			}
		}
		panic("no enum value " + wire)
	},
	"enumMessage": func(e *Enum) string {
		quoted := make([]string, len(e.Values))
		for i, v := range e.Values {
			quoted[i] = fmt.Sprintf("%q", v.Wire)
		}
		if len(quoted) == 2 {
			return "must be " + quoted[0] + " or " + quoted[1]
		}
		return "must be one of " + strings.Join(quoted, ", ")
	},
	"goType": func(f Field) string {
		switch f.Kind {
		case "enum":
			return f.Enum.Name
		case "boolean":
			return "bool"
		case "integer":
			return "int"
		case "number":
			return "float64"
		}
		return "string"
	},
	"storeType": func(f Field) string {
		switch f.Kind {
		case "boolean":
			return "bool"
		case "integer":
			return "int"
		case "number":
			return "float64"
		}
		return "string"
	},
	// oapi-codegen makes an enum its own type and a number a float32.
	"toWire": func(f Field, expr string) string {
		switch f.Kind {
		case "enum":
			return "api." + f.Enum.Name + "(" + expr + ")"
		case "number":
			return "float32(" + expr + ")"
		}
		return expr
	},
	"toEntity": func(f Field, expr string) string {
		switch f.Kind {
		case "enum":
			return "entity." + f.Enum.Name + "(" + expr + ")"
		case "number":
			return "float64(" + expr + ")"
		}
		return expr
	},
	"emptyTS": func(f Field) string {
		switch f.Kind {
		case "enum":
			return "'" + f.Enum.Values[0].Wire + "'"
		case "boolean":
			return "false"
		case "integer", "number":
			return "0"
		}
		return "''"
	},
}

type index struct {
	Collection string       `json:"collection"`
	Fields     []indexField `json:"fields"`
}

type indexField struct {
	FieldPath string `json:"field_path"`
	Order     string `json:"order"`
}

// firestoreIndexes lists the composite indexes each resource's List query needs.
func firestoreIndexes(model *Model) ([]byte, error) {
	indexes := map[string]index{}
	byCreatedAt := func(r *Resource, field, name string) {
		indexes[r.Collection+"_by_"+name+"_and_created_at"] = index{
			Collection: r.Collection,
			Fields:     []indexField{{field, "ASCENDING"}, {"createdAt", "DESCENDING"}},
		}
	}
	for _, r := range model.Resources {
		if r.Visibility != nil {
			byCreatedAt(r, r.Visibility.JSON, snake(r.Visibility.JSON))
		}
		if r.Visibility != nil || r.ReadAccess == "owner" {
			byCreatedAt(r, "ownerId", "owner")
		}
	}
	out, err := json.MarshalIndent(map[string]any{"firestore_indexes": indexes}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// write replaces every generated file, removing pages for resources the spec no longer has.
func write(root string, files map[string][]byte) error {
	stale, err := filepath.Glob(filepath.Join(root, pages, "*.tsx"))
	if err != nil {
		return err
	}
	for _, path := range stale {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	for path, content := range files {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// propertyOrder reads each schema's properties in the order the spec writes them, which the
// loader's maps don't keep, so generated forms list fields as the spec does.
func propertyOrder(raw []byte) (map[string][]string, error) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties yaml.Node `yaml:"properties"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	order := map[string][]string{}
	for name, schema := range doc.Components.Schemas {
		for i := 0; i+1 < len(schema.Properties.Content); i += 2 {
			order[name] = append(order[name], schema.Properties.Content[i].Value)
		}
	}
	return order, nil
}

func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}
