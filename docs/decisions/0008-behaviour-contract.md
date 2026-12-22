# 8. The behaviour contract

## Context

`openapi.yaml` says what a request looks like, not what the app should do with it. Business rules sat in prose, code and test names, so nobody could review them in one place, and an agent could change one without anybody noticing.

## Decision

- **Business rules are Gherkin scenarios** in `services/backend/features/*.feature`, one file per area, run by `go test` through [godog](https://github.com/cucumber/godog). The owner reviews the scenarios; agents write the code beneath them.
  - Each `Rule:` is one sentence with an ID (`NOTES-1`) that issues, pull requests and comments can cite. The reason goes below it when it isn't obvious.
  - Scenarios describe what a caller sees. How it is achieved stays in these records, and shapes and limits on a single field stay in `openapi.yaml` and the entities' tests.
  - An undefined step fails the run.
- **The scenarios run against the in-memory fakes and the Firestore emulator** (`internal/service/features_test.go`). A rule the Firestore adapter enforces, such as a unique username, has its own copy in the fakes, so passing there proves nothing about the real one.
- **They live inside the Go module.** Go's test cache doesn't watch files outside it, so a changed scenario in `packages/` would report the previous result.
- **Changing a rule is marked.** The required `behaviour-change` check fails when a pull request edits or removes a line of a `.feature` file or of `features_test.go`, unless its body has a `Behaviour-Change:` line saying which rule changes and why. Adding lines is free, and so is realigning a table.
  - It makes a change visible, not impossible: agents open pull requests as the owner and can write the line themselves. They ask first.
  - It doesn't notice a line added inside an existing scenario, or a rule broken in code that no scenario covers.
- **Prose specification frameworks were not adopted** (OpenSpec, Spec Kit). Nothing checks their specifications against the code.

## Consequences

- A feature with a new rule starts with its scenario, agreed before the code is written (the `implement-issue` skill).
- A new kind of step needs a definition in `features_test.go`. Prefer the generic ones (`ann sends GET /notes`).
- A rule that lives only in the frontend has no runner yet. An app that needs one can add `vitest-cucumber` and `services/frontend/features`, and add its step files to the check.
