---
name: test-writing
description: Add, revise, or stabilize unit, integration, and regression tests. Use when writing tests for new behavior or bug fixes, deciding test scope, or fixing flaky or slow coverage.
---

# Write Maintainable Tests

## 1. Decide Scope and Coverage

1. Read the repository's testing guidance and the closest existing tests before adding new files.
2. Add or revise a test when the user or repository requires coverage, or when existing tests would miss a concrete behavior or regression. Extend the closest cohesive test file when it fits cleanly.
3. Choose the smallest test level that exercises the real contract or normal entry point:
   - Test pure business rules and edge combinations with fast unit tests.
   - Use focused integration tests when behavior spans layers or trust boundaries.
   - Reserve UI/E2E tests for core user journeys and interaction failures (request wiring, visible errors, permissions, recovery, navigation, keyboard behavior).

## 2. Guardrails Against Brittle or Fake Tests

- **Assert observable contracts, not internal wiring.** Do not mock away the unit under test, assert internal call sequences that can legitimately change, or duplicate production logic inside mocks.
- **Never weaken assertions or skip failing tests** (`skip`, `xfail`, loose matchers) to make a failing suite pass.
- **Avoid flaky synchronization.** Wait for observable completion or state changes instead of fixed sleeps unless elapsed time itself is under test.
- **Keep tests fast and isolated.** Use deterministic inputs, existing helpers, and the smallest meaningful fixture. Do not add standalone tests that merely mirror styling or incidental copy.
- **Keep disposable checks out of commits.** Do not commit exploratory smoke scripts, ad-hoc logs, or heavyweight E2E suites that materially inflate CI runtime.
- **Ask before adding test overhead.** Before introducing a new test dependency, large fixture, or heavier CI workflow, explain what regression it covers and its maintenance/CI cost.

## 3. Verify

- Run the focused test suite using the repository's normal command.
- For a bug fix, confirm the new test reproduces the failure before the fix (when safely reproducible) and passes afterward.
- Inspect `git status` and the final diff to ensure no temporary test files or artifacts remain. Report the exact commands run and any uncovered edge cases.
