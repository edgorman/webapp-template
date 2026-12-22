# 8. The behaviour contract

## Context

`openapi.yaml` says what a request looks like, not what the app should do with it. Business rules left in prose, code and test names can't be reviewed in one place, and an agent can change one without anybody noticing.

## Decision

- **Business rules are Gherkin scenarios** in `services/<service>/features/*.feature`, one file per area, run by that service's own tests. The owner reviews the scenarios; agents write the code beneath them.
  - A rule goes in the service that enforces it. One that two services enforce, such as keeping a private note private, has scenarios in both.
  - Each `Rule:` is one sentence with an ID (`NOTES-1`), unique across services, that issues, pull requests and comments can cite. The reason goes below it when it isn't obvious.
  - Scenarios describe what a person or caller sees. How it is achieved stays in these records, and shapes and limits on a single field stay in `openapi.yaml` and the entities' tests.
- **Each language has one runner**, and every service in that language uses it. The step definitions are shared by all of a service's scenarios.

  | | Runner | Step definitions |
  | --- | --- | --- |
  | Go | [godog](https://github.com/cucumber/godog), from `go test` | `features_test.go`, beside the code it calls |
  | TypeScript | [QuickPickle](https://github.com/dnotes/quickpickle), a Vitest plugin | `features/steps.ts` |

- **Every scenario runs.** An undefined step or a file that doesn't parse fails, and no tag skips a scenario: QuickPickle's `@skip`, `@todo` and similar tags are turned off in `vite.config.ts`, because adding one would get past the check below.
- **The backend's scenarios run against the in-memory fakes and the Firestore emulator.** A rule the Firestore adapter enforces, such as a unique username, has its own copy in the fakes, so passing there proves nothing about the real one.
- **They live inside the service.** Go's test cache doesn't watch files outside the module, so a changed scenario in `packages/` would report the previous result.
- **Changing a rule is marked.** The required `behaviour-change` check fails when a pull request edits or removes a line in any `services/*/features` or `features_test.go`, unless its body has a `Behaviour-Change:` line saying which rule changes and why. Adding lines is free, and so is realigning a table.
  - It makes a change visible, not impossible: agents open pull requests as the owner and can write the line themselves. They ask first. The folders also need a code owner's approval ([5](0005-ci.md)).
  - It doesn't notice a line added inside an existing scenario, or a rule broken in code that no scenario covers.
- **Prose specification frameworks aren't used** (OpenSpec, Spec Kit). Nothing checks their specifications against the code.

## Consequences

- A feature with a new rule starts with its scenario, agreed before the code is written (the `implement-issue` skill).
- A new kind of step needs a definition. Prefer the generic ones (`ann sends GET /notes`).
- A new service adds a `features` folder and its language's runner with its first rule. The check and `CODEOWNERS` already cover it. A service in another language adds a row to the table, and its step definitions to the check if they are outside `features`.
