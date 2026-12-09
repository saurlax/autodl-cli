---
name: docs-writing
description: Write or revise README files, user guides, usage references, and technical explanations. Use for documentation structure, executable examples, localization, or accuracy checks; use spec-writing for normative contracts, protocols, RFCs, or architecture specifications.
---

# Write and Revise Documentation

Consult the [anti-defensive writing guide](../../guides/anti-defensive-writing.md) when available for voice, qualifications, and substantive edits. Follow the destination's language and publishing conventions. For normative contracts, use [spec-writing](../spec-writing/SKILL.md).

## 1. Establish Reader and Job

- Identify what readers need to understand or accomplish.
- **Guides / tutorials:** Lead with the first successful path. Place common options next, then troubleshooting and rare cases where readers can find them.
- **References:** Start with the lookup structure readers need (tables, signatures, defaults).
- **Local edits:** Preserve the existing voice, language, and document structure unless restructuring is part of the request.

## 2. Verify Against the Source of Truth

- Read the owning contract, implementation, and adjacent docs before writing.
- Verify every command, public name, CLI flag, config key, default value, and output against actual code—never document unverified or imagined flags.
- Run executable examples through their normal entry point when feasible. State prerequisites and constraints next to the step that requires them.

## 3. Choose Appropriate Detail

- Keep user guides focused on public behavior and actionable steps; keep research history and verification logs out of READMEs.
- In architecture explanations, follow the main execution path and explain ownership or design decisions that affect outcomes. Use a compact Mermaid diagram when it clarifies a flow or relationship.
- For README initialization in a new project, use the [README template](../create-project/assets/README.template.md) when available.

## 4. Preserve Navigation and Verify

- Check inbound links and anchors before moving or renaming headings. Update related indexes, nav files, translations, and metadata when applicable.
- Update generated documentation through its owning source rather than editing generated output directly.
- Verify all changed paths, cross-references, commands, and rendered behavior. Run the repository's documentation checks and report any verification limit that affects how readers should use the doc.
