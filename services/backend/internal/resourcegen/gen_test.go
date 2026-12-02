package main

import (
	"os"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// taskSpec declares a resource unlike notes: owner-only reads, no visibility, and every field kind.
const taskSpec = `
openapi: 3.0.3
info: { title: t, version: '1' }
paths:
  /tasks:
    get:
      operationId: listTasks
      x-access: owner
      security: [{ bearerAuth: [] }]
      parameters:
        - { name: limit, in: query, schema: { type: integer } }
        - { name: startAfter, in: query, schema: { type: string, format: date-time } }
        - { name: startAfterId, in: query, schema: { type: string } }
      responses: { '200': { description: ok } }
    post:
      operationId: createTask
      x-access: owner
      security: [{ bearerAuth: [] }]
      responses: { '201': { description: ok } }
  /tasks/{id}:
    parameters: [{ name: id, in: path, required: true, schema: { type: string } }]
    get:
      operationId: getTask
      x-access: owner
      security: [{ bearerAuth: [] }]
      responses: { '200': { description: ok } }
    put:
      operationId: updateTask
      x-access: owner
      security: [{ bearerAuth: [] }]
      responses: { '200': { description: ok } }
    delete:
      operationId: deleteTask
      x-access: owner
      security: [{ bearerAuth: [] }]
      responses: { '204': { description: ok } }
components:
  securitySchemes:
    bearerAuth: { type: http, scheme: bearer }
  schemas:
    Priority: { type: string, enum: [low, high] }
    Task:
      type: object
      x-resource: { collection: tasks, request: TaskRequest, page: TaskPage, title: name }
      required: [id, authorUsername, name, done, estimate, weight, priority, createdAt, updatedAt]
      properties:
        id: { type: string }
        authorUsername: { type: string }
        name: { type: string }
        done: { type: boolean }
        estimate: { type: integer }
        weight: { type: number }
        priority: { $ref: '#/components/schemas/Priority' }
        createdAt: { type: string, format: date-time }
        updatedAt: { type: string, format: date-time }
    TaskRequest:
      type: object
      required: [name, done, estimate, weight, priority]
      properties:
        name: { type: string, minLength: 1, maxLength: 80, x-trim: true }
        done: { type: boolean }
        estimate: { type: integer }
        weight: { type: number }
        priority: { $ref: '#/components/schemas/Priority' }
    TaskPage:
      type: object
      required: [tasks, hasMore]
      properties:
        tasks: { type: array, items: { $ref: '#/components/schemas/Task' } }
        hasMore: { type: boolean }
`

func modelFrom(t *testing.T, raw string) (*Model, error) {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	order, err := propertyOrder([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return buildModel(spec, order)
}

func TestRender_OwnerOnlyResourceWithEveryFieldKind(t *testing.T) {
	model, err := modelFrom(t, taskSpec)
	if err != nil {
		t.Fatal(err)
	}
	files, err := render(model)
	if err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string][]string{
		backend + "entity/resources_gen.go": {
			"ActionRead:   AccessOwner",
			"Done      bool",
			"Estimate  int",
			"Weight    float64",
			"minLengthMessage(1)",
			`Message: "must be \"low\" or \"high\""`,
		},
		backend + "repository/firestore/resources_gen.go":       {`query := r.collection.Where("ownerId", "==", uid)`},
		backend + "service/resources_gen.go":                    {"Weight:         float32(x.Weight)", "candidate.SetWeight(float64(body.Weight))"},
		pages + "TaskEditor.tsx":                                {`type="checkbox"`, `type="number"`, "priorityValues.map", "EMPTY: TaskRequest = { name: '', done: false, estimate: 0, weight: 0, priority: 'low' }"},
		frontend + "routes.tsx":                                 {"path: '/task/:id/edit'"},
		"infrastructure/env/firestore_indexes.auto.tfvars.json": {`"tasks_by_owner_and_created_at"`},
	} {
		got := string(files[path])
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s lacks %q:\n%s", path, w, got)
			}
		}
	}
}

func TestBuildModel_RefusesInconsistentSpecs(t *testing.T) {
	for _, tt := range []struct{ name, from, to, wantErr string }{
		{"owner write that admits anonymous callers", "operationId: createTask\n      x-access: owner\n      security: [{ bearerAuth: [] }]",
			"operationId: createTask\n      x-access: owner\n      security: [{ bearerAuth: [] }, {}]", "must require a credential"},
		{"public write", "operationId: deleteTask\n      x-access: owner\n      security: [{ bearerAuth: [] }]",
			"operationId: deleteTask\n      x-access: public\n      security: [{}]", "must be x-access: owner"},
		{"missing x-access", "operationId: getTask\n      x-access: owner\n", "operationId: getTask\n", "needs x-access"},
		{"optional request property", "required: [name, done, estimate, weight, priority]", "required: [name, done, estimate, weight]", "must be required"},
		{"unknown title field", "title: name }", "title: nope }", "not a request property"},
		{"missing operation", "    delete:\n      operationId: deleteTask", "    patch:\n      operationId: deleteTask", "is missing"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			spec := strings.Replace(taskSpec, tt.from, tt.to, 1)
			if spec == taskSpec {
				t.Fatalf("the replacement %q did not apply", tt.from)
			}
			if _, err := modelFrom(t, spec); err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

// TestRender_MatchesTheCommittedOutput is the drift check for the real spec.
func TestRender_MatchesTheCommittedOutput(t *testing.T) {
	raw, err := os.ReadFile("../../../../packages/api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	model, err := modelFrom(t, string(raw))
	if err != nil {
		t.Fatal(err)
	}
	files, err := render(model)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range files {
		got, err := os.ReadFile("../../../../" + path)
		if err != nil || string(got) != string(want) {
			t.Errorf("%s is out of date: run moon run packages/api:generate", path)
		}
	}
}
