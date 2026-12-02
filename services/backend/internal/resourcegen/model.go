package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// A Resource is one schema carrying x-resource, with its five CRUD operations.
type Resource struct {
	Name       string // Note
	Var        string // note
	Collection string // notes, also the API path /notes
	Segment    string // note, the frontend path /note/{id}
	Plural     string // Notes
	Request    string
	Page       string
	Fields     []Field
	Title      *Field
	Summary    *Field
	Visibility *Field
	ReadAccess string
	Access     map[string]string // action -> public | owner
}

type Field struct {
	JSON      string // title
	Go        string // Title
	TS        string // title
	Label     string
	Kind      string // string | enum | boolean | integer | number
	Enum      *Enum
	MaxLength int
	MinLength int
	Trim      bool
	Multiline bool
	Required  bool
}

type Enum struct {
	Name   string
	Values []EnumValue
}

type EnumValue struct {
	Go   string
	Wire string
}

type Model struct {
	Resources []*Resource
	Enums     []*Enum
}

var actions = map[string]string{"list": "read", "get": "read", "create": "create", "update": "update", "delete": "delete"}

func buildModel(spec *openapi3.T, order map[string][]string) (*Model, error) {
	model := &Model{}
	enums := map[string]*Enum{}

	names := make([]string, 0, len(spec.Components.Schemas))
	for name := range spec.Components.Schemas {
		names = append(names, name)
	}
	slices.Sort(names)

	for _, name := range names {
		schema := spec.Components.Schemas[name].Value
		raw, ok := schema.Extensions["x-resource"]
		if !ok {
			continue
		}
		ext, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s: x-resource must be a map", name)
		}
		r, err := buildResource(spec, name, schema, ext, enums, order[schemaOrderKey(ext)])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		model.Resources = append(model.Resources, r)
	}

	for _, name := range sortedKeys(enums) {
		model.Enums = append(model.Enums, enums[name])
	}
	return model, nil
}

func buildResource(spec *openapi3.T, name string, schema *openapi3.Schema, ext map[string]any, enums map[string]*Enum, order []string) (*Resource, error) {
	str := func(key string) string { v, _ := ext[key].(string); return v }
	r := &Resource{
		Name:       name,
		Var:        lowerFirst(name),
		Collection: str("collection"),
		Request:    str("request"),
		Page:       str("page"),
		Access:     map[string]string{},
	}
	if r.Collection == "" || r.Request == "" || r.Page == "" {
		return nil, fmt.Errorf("x-resource needs collection, request and page")
	}
	r.Plural = upperFirst(r.Collection)
	r.Segment = strings.ReplaceAll(snake(name), "_", "-")

	for _, field := range []string{"id", "authorUsername", "createdAt", "updatedAt"} {
		if _, ok := schema.Properties[field]; !ok || !slices.Contains(schema.Required, field) {
			return nil, fmt.Errorf("must have the required property %q, which the server sets", field)
		}
	}

	request, ok := spec.Components.Schemas[r.Request]
	if !ok {
		return nil, fmt.Errorf("request schema %q does not exist", r.Request)
	}
	page, ok := spec.Components.Schemas[r.Page]
	if !ok || page.Value.Properties[r.Collection] == nil || page.Value.Properties["hasMore"] == nil {
		return nil, fmt.Errorf("page schema %q must exist with %q and hasMore", r.Page, r.Collection)
	}

	for _, prop := range sortedKeys(request.Value.Properties) {
		if _, ok := schema.Properties[prop]; !ok {
			return nil, fmt.Errorf("request property %q is missing from %s", prop, name)
		}
		field, err := buildField(prop, request.Value.Properties[prop], slices.Contains(request.Value.Required, prop), enums)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", r.Request, prop, err)
		}
		r.Fields = append(r.Fields, field)
	}
	slices.SortStableFunc(r.Fields, func(a, b Field) int {
		return slices.Index(order, a.JSON) - slices.Index(order, b.JSON)
	})

	pick := func(key string) (*Field, error) {
		want := str(key)
		if want == "" {
			return nil, nil
		}
		for i := range r.Fields {
			if r.Fields[i].JSON == want {
				return &r.Fields[i], nil
			}
		}
		return nil, fmt.Errorf("x-resource.%s names %q, which is not a request property", key, want)
	}
	var err error
	if r.Title, err = pick("title"); err != nil {
		return nil, err
	}
	if r.Summary, err = pick("summary"); err != nil {
		return nil, err
	}
	if r.Visibility, err = pick("visibility"); err != nil {
		return nil, err
	}
	if r.Title == nil || r.Title.Kind != "string" {
		return nil, fmt.Errorf("x-resource.title must name a string property")
	}
	if r.Summary != nil && r.Summary.Kind != "string" {
		return nil, fmt.Errorf("x-resource.summary must name a string property")
	}
	if r.Visibility != nil && (r.Visibility.Enum == nil || !r.Visibility.Enum.has("public")) {
		return nil, fmt.Errorf("x-resource.visibility must name an enum property with a public value")
	}

	if err := bindOperations(spec, r); err != nil {
		return nil, err
	}
	return r, nil
}

func buildField(name string, ref *openapi3.SchemaRef, required bool, enums map[string]*Enum) (Field, error) {
	schema := ref.Value
	f := Field{JSON: name, Go: upperFirst(name), TS: name, Required: required, Label: schema.Title}
	if f.Label == "" {
		f.Label = upperFirst(name)
	}
	f.Trim, _ = schema.Extensions["x-trim"].(bool)
	f.Multiline, _ = schema.Extensions["x-multiline"].(bool)

	switch {
	case len(schema.Enum) > 0:
		if ref.Ref == "" {
			return f, fmt.Errorf("an enum must be a $ref to a named schema")
		}
		enumName := ref.Ref[strings.LastIndex(ref.Ref, "/")+1:]
		enum, ok := enums[enumName]
		if !ok {
			enum = &Enum{Name: enumName}
			for _, v := range schema.Enum {
				wire, ok := v.(string)
				if !ok {
					return f, fmt.Errorf("enum values must be strings")
				}
				enum.Values = append(enum.Values, EnumValue{Go: enumName + goIdent(wire), Wire: wire})
			}
			enums[enumName] = enum
		}
		f.Kind, f.Enum = "enum", enum
	case schema.Type.Is("string"):
		if schema.Format != "" {
			return f, fmt.Errorf("format %q is not supported", schema.Format)
		}
		f.Kind = "string"
		if schema.MaxLength != nil {
			f.MaxLength = int(*schema.MaxLength)
		}
		f.MinLength = int(schema.MinLength)
	case schema.Type.Is("boolean"):
		f.Kind = "boolean"
	case schema.Type.Is("integer"):
		f.Kind = "integer"
	case schema.Type.Is("number"):
		f.Kind = "number"
	default:
		return f, fmt.Errorf("type %v is not supported", schema.Type)
	}
	if !required {
		return f, fmt.Errorf("every request property must be required, since PUT replaces the whole resource")
	}
	return f, nil
}

func bindOperations(spec *openapi3.T, r *Resource) error {
	want := map[string][2]string{
		"list":   {"/" + r.Collection, "GET"},
		"create": {"/" + r.Collection, "POST"},
		"get":    {"/" + r.Collection + "/{id}", "GET"},
		"update": {"/" + r.Collection + "/{id}", "PUT"},
		"delete": {"/" + r.Collection + "/{id}", "DELETE"},
	}
	ids := map[string]string{
		"list": "list" + r.Plural, "create": "create" + r.Name, "get": "get" + r.Name,
		"update": "update" + r.Name, "delete": "delete" + r.Name,
	}
	for _, op := range sortedKeys(want) {
		path, method := want[op][0], want[op][1]
		item := spec.Paths.Find(path)
		if item == nil || item.GetOperation(method) == nil {
			return fmt.Errorf("%s %s (%s) is missing", method, path, ids[op])
		}
		operation := item.GetOperation(method)
		if operation.OperationID != ids[op] {
			return fmt.Errorf("%s %s must have operationId %s", method, path, ids[op])
		}
		access, _ := operation.Extensions["x-access"].(string)
		if access != "public" && access != "owner" {
			return fmt.Errorf("%s needs x-access: public or owner", ids[op])
		}
		anonymous := operation.Security == nil || len(*operation.Security) == 0
		if operation.Security != nil {
			for _, req := range *operation.Security {
				anonymous = anonymous || len(req) == 0
			}
		}
		if access == "owner" && anonymous {
			return fmt.Errorf("%s is x-access: owner, so its security must require a credential", ids[op])
		}
		if access == "public" && !anonymous {
			return fmt.Errorf("%s is x-access: public, so its security must include {}", ids[op])
		}
		if op != "list" && op != "get" && access != "owner" {
			return fmt.Errorf("%s writes, so it must be x-access: owner", ids[op])
		}
		r.Access[op] = access
	}
	if r.Access["list"] != r.Access["get"] {
		return fmt.Errorf("list%s and get%s must share their x-access", r.Plural, r.Name)
	}
	r.ReadAccess = r.Access["get"]
	if r.Visibility != nil && r.ReadAccess != "public" {
		return fmt.Errorf("x-resource.visibility only makes sense when reads are x-access: public")
	}
	list := spec.Paths.Find("/" + r.Collection).Get
	for _, param := range []string{"limit", "startAfter", "startAfterId"} {
		if list.Parameters.GetByInAndName("query", param) == nil {
			return fmt.Errorf("list%s needs the query parameter %s", r.Plural, param)
		}
	}
	return nil
}

func (e *Enum) has(wire string) bool {
	return slices.ContainsFunc(e.Values, func(v EnumValue) bool { return v.Wire == wire })
}

func schemaOrderKey(ext map[string]any) string {
	request, _ := ext["request"].(string)
	return request
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func goIdent(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
	for i, p := range parts {
		parts[i] = upperFirst(p)
	}
	return strings.Join(parts, "")
}
