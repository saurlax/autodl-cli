---
name: code-review
description: Review code changes for material defects or audit repository consistency, specification conformance, and obsolete paths. Use when the user requests a review or audit, or for an independent post-implementation risk review. Do not run automatically on routine local edits.
---

# Code Review

For a repository or revision-range consistency audit, follow [the audit guide](references/repository-consistency.md) for scope and evidence rules, and apply the severity and reporting rules below.

## Mode Selection

- **Mode 1 — Review / Audit (default, read-only):** Do not edit files, commit, or mutate repository state unless the user explicitly asks for fixes or publication.
- **Mode 2 — Applying Review Findings:** Only when the user asks to address findings. Independently verify each finding against the code, specification, and tests before editing; keep repairs scoped to the reviewed change unless the user expands scope.

## When to Request Independent Review

- Request independent review when the user asks for it, when a material change affects architecture, public contracts, permissions, persistent state, concurrency, recovery, or cross-component interactions, or when a specific uncertainty warrants a second assessment.
- Base review depth on risk. Routine documentation, formatting, generated files, mechanical renames, straightforward test edits, and small fixes with focused coverage need targeted verification rather than a full review.
- Default to reviewing the diff and the invariants it directly touches. Expand to architectural depth when evidence connects another component or the design itself is in question.
- Give an independent reviewer the exact diff or files, intended behavior, affected boundaries and invariants, requested depth, and any concrete question to resolve.

## Review Procedure

1. **Establish the basis:** Identify base and candidate before evaluating findings. Use the user's stated base when provided; for a PR, use its target and candidate diff; for uncommitted work, include relevant staged, unstaged, and new files.
2. **Trace real paths:** Read the diff first, then consult surrounding implementation, specifications, and tests. Trace affected inputs, state changes, side effects, error paths, permissions, persistence, concurrency, recovery, performance, or observability as applicable.
3. **Verify before reporting (anti-false-positive gate):** Confirm every potential finding against actual symbol definitions, callers, contracts, and tests. Never report speculative edge cases (for example, assuming an upstream caller skips validation without checking the caller). Stop once affected paths and constraints are covered.

## What Qualifies as a Finding

- In a change review, report issues the change introduces, makes materially worse, or must address to deliver the requested behavior. Raise an existing defect only when the change worsens it or starts relying on the broken behavior.
- In a full audit, established defects in the requested scope qualify even when they predate the target revision.
- Every finding must have a concrete trigger, a meaningful effect, a connection to the reviewed scope, and a proportionate minimal fix. Keep speculative risks, style preferences, cosmetic nitpicks, and unrelated refactors out of findings.

## Severity Levels

| Priority | Use when |
| --- | --- |
| P0 | Exploitable security defect, data loss or corruption, outage, or critical workflow failure with no reasonable workaround. |
| P1 | Verified high-impact defect in core behavior, architecture, reliability, permissions, data integrity, or a critical workflow that must be fixed before merge. |
| P2 | Concrete non-blocking issue introduced or worsened by the change with a credible trigger and meaningful cost. |
| P3 | Bounded optional improvement with clear benefit. Include only when the user asks for optional improvements or exhaustive feedback. |

- Use P0 and P1 only when evidence establishes the severity and consequence.
- A missing test warrants a finding only when you can name a specific concrete regression risk.

## Output Format

Report findings in severity order (`P0` -> `P3`). Keep praise, narration, and generic advice out of the output.

```markdown
## Review Basis
- Base / Candidate: <ref or scope>

## Findings
- **[P1] <Short title>** — `<path>:<line>`
  - **Trigger:** <Concrete input, state, or execution path>
  - **Impact:** <Observed or demonstrable effect and why this change causes/worsens it>
  - **Minimal fix:** <Smallest coherent remedy>

## Discussion Needed
- <Material unresolved decision on behavior, scope, architecture, or merge readiness; state available evidence and what depends on it. Omit section if none.>

## Verification Gaps
- <Only mention unverified checks that materially affect confidence. Omit section if none.>
```

- A review can finish with zero findings. Report `No actionable findings.` directly along with the review basis and any material verification gap.

## Applying Review Findings (Mode 2)

- Treat incoming review feedback as evidence to verify, not blind instructions. Confirm each finding against code, specs, and tests before changing code; explain disagreements when they materially affect correctness or scope.
- Reopen a clean review when the diff or underlying evidence materially changes.
