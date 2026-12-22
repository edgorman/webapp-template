---
name: implement-issue
description: Take one GitHub issue in this repository from issue to open pull request - read it and its parent, check its blockers are merged, implement it against its acceptance criteria, verify, and open the PR. Use when asked to implement, work on, or pick up an issue or sub-issue by number.
argument-hint: <issue number>
---

# Implementing an issue

The issue to implement: $ARGUMENTS. If that's empty, use the one named in the request.

Rules for the code itself are in the root `AGENTS.md` and `docs/decisions/`, and CI and PR conventions are in the `steward` skill. This is only the order of work.

## 1. Read before touching anything

- Read the issue and its comments. If it has a parent, read that too: it usually holds the order of work (e.g. a chain table of sub-issues) and context the sub-issue leaves out.
- **Blockers**: everything the issue or its parent says it depends on must be closed. If one is still open, stop and say which.
- **Already taken**: if an open PR already closes this issue, stop and link it.
- **Stale issues**: an issue is often written before the change that lands just ahead of it. Where it contradicts the current code, `AGENTS.md` or a decision record, follow the code and say so in the PR body. If the contradiction changes what should be built, stop and ask.

## 2. Agree the rules

Business rules are the scenarios in `services/*/features`, each in the service that enforces it (`docs/decisions/0008-behaviour-contract.md`).

- If the issue adds or changes a rule, write its scenarios before any other code, from the issue's "Rules and examples". Include who is refused and what happens at the edges.
- Show the user the new and changed scenarios, list anything the issue left open as a question, and stop until they agree. Don't fill a gap with a rule of your own.
- An issue that changes no rule skips this step. Say so in the PR body.

## 3. Implement

- Start the branch (in a cloud session, the one the session was given) from an up-to-date `origin/main`.
- Work through the acceptance criteria one at a time. The agreed scenarios are criteria too, and they fail until the code is right. An issue with no criteria and no rules gets its criteria from the problem it describes; write them into the PR body.
- Keep to the issue's scope. List anything else you find in the PR body as a follow-up instead of fixing it here.

## 4. Verify

- Run steward's "Before any push" commands.
- Check every acceptance criterion and record how: a command and its result, or why it can't be checked here (`:validate` and `services/backend:image` can't run in a cloud session).
- Run `/code-review` on the diff and fix what it finds before opening the PR.

## 5. Open the PR

- Title and body per steward's "Branch and merge rules", labelled with the areas it checks. The body's `Closes #<n>` line is what closes the issue on merge.
- If an existing rule changed, add the `Behaviour-Change:` line the user agreed to.
- Under Testing, list the commands you ran and each acceptance criterion with its result.
- From here the PR is steward's.

## 6. After merge

- If the issue is still open, close it as completed.
- If it was its parent's last open sub-issue, close the parent too, with a comment listing the PRs that delivered it.
