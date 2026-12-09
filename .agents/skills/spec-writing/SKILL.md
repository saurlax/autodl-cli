---
name: spec-writing
description: Write or revise normative technical specifications, RFCs, ADRs, and design contracts for accepted APIs, protocols, domain models, lifecycles, and compatibility boundaries. Use when a decision changes what implementations or consumers can rely on; use docs-writing for READMEs, user guides, and tutorials. Ordinary implementation details do not require a spec rewrite.
---

# Write a Technical Specification

Maintain specifications as the current, internally consistent accepted design. Consult the [anti-defensive writing guide](../../guides/anti-defensive-writing.md) when available.

## 1. Establish Authority and Owner

- Read the nearest architecture or specification index and the document owning the changed concept. Search affected terms, states, schemas, and claims across related specs.
- Record accepted decisions supplied by the user or concluded discussion. Do not infer a new product or architecture decision from implementation behavior alone.
- Keep accepted contracts separate from working notes, proposals, or rejected alternatives. When a material choice remains open, label it clearly as an open decision and state what would resolve it.
- Each durable fact has one owning contract. Update that owner first, then repair affected summaries, catalogs, reading paths, and incoming links.

## 2. Choose Structure and Model Flows

- Read [structure-and-template.md](references/structure-and-template.md) when creating or splitting a specification, changing ownership/navigation, or choosing sections and representations. Ordinary edits can retain existing structure.
- Trace representative flows (create, continue, change, cancel, read, resume) before drafting fields or APIs. Identify which layer is authoritative and what establishes completion.
- Give identity, revision, and compatibility axes independent names only when their semantics differ. Label conceptual schemas explicitly and distinguish them from serialized wire formats.
- Omit private implementation details that can change without affecting observable behavior, ownership, security, or compatibility.

## 3. Write Checkable Conditions

- Write in present tense with verifiable statements. Use `must` for genuine invariants or compatibility constraints.
- Specify relevant inputs, outputs, ordering, state transitions, authority, and invariants.
- Include observable behavior for failures, retries, cancellation, reconciliation, and unknown outcomes whenever an operation exposes them. Distinguish failure before dispatch from unknown outcome after possible side effects.
- State security boundaries and compatibility/migration rules where they apply. State what a result records and which evidence establishes completion when they are separate.

## 4. Check Consistency

- Search for conflicting terminology, stale references, duplicate owners, and mismatches between prose, schemas, tables, and Mermaid diagrams.
- Separate identity from authority, routing from authorization, observation from durable commitment, and acceptance from external delivery.
- Verify against the accepted decision and relevant code or tests. For a broader specification-to-code audit, use [code-review](../code-review/SKILL.md).
