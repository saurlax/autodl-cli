# Specification Structure and Contract Template

Use this reference when creating or splitting a specification, reorganizing navigation, or choosing sections and representations. Adapt the structure to the contract; it is not a mandatory heading checklist.

## Information Hierarchy

| Layer | Owns |
| --- | --- |
| Top-level `spec/README.md` (or index) | System definition, components, dependency direction, global authority, top-level navigation |
| Subsystem `README.md` | Subsystem catalog, reading paths, authority rules, terminology conventions |
| `00-overview.md` | Subsystem architecture, boundaries, major components, end-to-end flow, stable principles |
| Detail contract document | One cohesive domain, API, lifecycle, protocol, security, compatibility, or packaging contract |

Update an existing owner when refining its contract. Add or split a document only when it owns a distinct authority or lifecycle that would otherwise mix responsibilities—length alone is not a reason to split.

## Adaptive Contract Template

Select sections that fit the subject; omit inapplicable sections and avoid overlapping sections that repeat the same rule:

```markdown
# <Contract Name>

## Design Position

<What the contract is, why this boundary exists, and which layer is authoritative.>

## Boundaries

<Ownership, scope, non-goals, and links to adjacent contracts.>

## <Core Model or Contract>

<Typed conceptual schema, field meanings, relationships, and authority. Label conceptual vs. wire formats explicitly.>

## <Flow or Lifecycle>

<Observable interactions, legal state transitions, preconditions, and independent completion boundaries.>

## Failure Semantics

<Observable outcomes, cancellation, retries, reconciliation, and unknown effects.>

## Compatibility

<Version axes, additive vs. breaking changes, deprecation, and migration owner.>

## Trade-offs

<Costs of the accepted design and which owner absorbs them.>

## Invariants

<Testable statements that implementations and reviews can verify.>
```

## Choosing a Representation

- **Ownership table:** Use when multiple layers participate in a flow; separate observations from the authority that commits durable completion.
- **Typed conceptual schema:** Use when relationships are clearer than prose; explicitly label conceptual types versus serialized wire formats and state field authority.
- **Mermaid state diagram:** Use for public or durable states, noting transition preconditions and terminal or retry semantics.
- **Mermaid sequence diagram:** Use for cross-boundary interactions; mark who accepts or commits each fact and distinguish independent boundaries (acceptance, execution, persistence, external delivery, telemetry).
- **Failure table:** Use to distinguish failure before dispatch from unknown outcome after possible side effects. Recommended columns: `Failure`, `Observable Outcome`, `Retry / Reconciliation`, `Authority`.

## Navigation and Terminology

- Link each foreign concept to its owning spec on first material use. Summaries may state conclusions but must not duplicate schemas, state machines, or field tables.
- Update incoming links, catalogs, and reading paths whenever ownership or filenames change.
- Preserve exact spelling and capitalization of named contracts. Define overloaded terms before use, and reserve `must` for genuine invariants or compatibility constraints.
- Keep orthogonal concepts separate: identity vs. authority, routing vs. authorization, observation vs. durable commitment, acceptance vs. delivery.
