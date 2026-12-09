# AGENTS.md

## Communication & Output

- Communicate in Chinese by default. Write code, identifiers, filenames, commit messages, and new repository documentation in English; preserve the existing language when editing localized docs or UI copy. Follow explicit language requests.
- Lead with the conclusion. Keep responses concise: skip process narration, decorative emoji, stacked hedges, and defensive disclaimers. State real uncertainty and its source once, next to the claim it affects.
- When drafting or revising substantive prose, documentation, or manuscripts, consult the [anti-defensive writing guide](.agents/guides/anti-defensive-writing.md) when available.
- Give candid feedback on the work. Name weak assumptions, state their practical consequence, and propose a better direction when one exists.

## Research & Scope

- Scale exploration to task risk. For local fixes, inspect only the directly affected code and tests. For non-trivial changes, read applicable repository and directory instructions, contribution rules, and conventions first, then trace real entry points, call paths, ownership boundaries, and specs before designing.
- For external dependencies, verify against local installed types, schemas, or docs first, and check official sources when available. Never guess API signatures; distinguish verified facts from assumptions.
- Keep diffs strictly scoped to the request. Do not refactor, reformat, or clean up unrelated code.

## Implementation

- Trace defects to the responsible invariant, interface, or state owner. Reuse existing logic and fix the root cause.
- Avoid defensive bloat:
  - Assume documented invariants inside trusted code. Validate untrusted input once at trust boundaries unless a downstream layer has its own independent trust boundary.
  - Handle failure modes backed by a contract or concrete execution path; let unexpected errors surface through the normal error-handling path. Avoid catch-all exception handlers, silent defaults, and speculative abstractions.
  - Retry transient reads only when delay is tolerable. Before retrying a write, establish how duplicates are detected or whether the first attempt succeeded.
  - Retain protections required for correctness, authorization, data integrity, and supported legacy data. When changing writes, retries, or concurrency, verify the relevant failure and recovery paths.
- Deliver end-to-end usable slices on one mainline (domain constraints and durable state -> application logic -> public interface -> UI) unless parallel implementation is explicitly requested. Use delegation only when authorized, for bounded investigations or independent review.

## Authorization & Decision Gate

- **Act directly** on well-supported, reversible choices. Use focused implementation tests for routine questions.
- **Stop and get confirmation before editing** when:
  - ambiguity materially changes the design or scope;
  - the change alters a public contract, persistent schema, or security boundary (state the decision and trade-offs first; use a proof of concept when a failed assumption could invalidate the architecture or force costly rework);
  - you need to add a new dependency, tool, large test fixture, or heavier validation/CI workflow (state why it is needed and its maintenance/CI cost).
- Audits and reviews are read-only unless fixes are requested. Local edits do not authorize committing, pushing, GitHub writes, merging, deploying, or releasing; loading a skill grants none of these permissions.
- Explicit user instructions take precedence over skill guidelines, subject to system and developer instructions.

## Verification & Git

- Verify behavior through its real entry point or focused tests. Never claim tests, builds, or checks passed without running them on the final code; report exact commands, outcomes, and material verification gaps.
- Use Conventional Commits with an English subject. Add a body when rationale, compatibility impact, or migration steps need explanation.
