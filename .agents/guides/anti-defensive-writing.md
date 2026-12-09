# Avoid Defensive Writing

- Lead with the conclusion. State what the code does, what the evidence shows, or where the result applies. Give the conditions needed to interpret or use the result.
- Remove caveats written solely to anticipate objections, stacked hedges, and reflexive negative contrasts. Keep qualifications that materially affect correctness, interpretation, or use. State each once, beside the claim or instruction it qualifies.
- Identify real uncertainty and its source. Explain disagreements using concrete evidence and trade-offs.
- Use the README to explain the project, its current capabilities, and how to run it. Put requirements next to the relevant commands. Keep research history and verification logs out of the README.

### State and qualify claims

- Begin paragraphs with the point they establish. Give each paragraph one job, then connect its evidence and reasoning to the larger argument.
- When a claim is too broad, narrow it, clarify its terms, or supply additional evidence. Keep qualifications that change validity, interpretation, scope of use, research design, or legal, ethical, and safety obligations.
- State a material limitation once, beside the affected method, result, or instruction. Carry it into a summary or conclusion when those passages need it to stand on their own.

### Revision procedure

1. Look for repetitive disclaimers, stacked hedges, caveat-first paragraphs, reflexive negative contrasts, self-undermining contribution statements, and transitions that do no logical work.
2. Identify what each sentence contributes. It may establish scope, explain a limitation, distinguish concepts, qualify evidence, repeat a point, or simply anticipate an objection.
3. Delete material that adds no evidence, logic, precision, or reader guidance. Recast useful qualifications as specific statements of scope when possible.
4. State the source of uncertainty. Keep a qualifier when it reflects how the evidence was collected or what the design can establish.
5. Rebuild the paragraph around the claim. Review the final draft for duplicated qualifications and sentences added solely to manage a hypothetical objection.

### Rewrite examples

| Situation | Direct phrasing |
| --- | --- |
| A case study has a limited scope | “We examined scheduling practices in three regional clinics from 2021 to 2024.” |
| A paper investigates one mechanism | “The analysis traces how queue visibility changes when patients choose to reschedule.” |
| An outcome depends on an interaction | “The effect of longer opening hours depends on staffing at each clinic.” |
| A method applies to particular tasks | “The method is suited to teams that need comparable estimates across sites.” |
| Evidence leaves a population claim open | “The interviews support this interpretation for the participating clinics. The study design does not estimate its prevalence elsewhere.” |

Use examples to guide phrasing. Verify the actual evidence before using any claim about scope, mechanisms, or advantages.

### Language and edit boundaries

- Keep local edits local. Preserve the draft's language unless the user requests a change. Apply the manuscript guidance when working on papers.
- In Chinese prose, replace vague claims about preliminary work, limited value, or room for improvement with the concrete scope of the evaluation. Keep warranted uncertainty and use claims of significance or superiority only when supported.
- In English prose, remove strings of tentative verbs while keeping genuine qualifications. Describe an association as an association unless the study design supports a causal claim.

## Research and Technical Writing

### Central contribution

- Identify whether the work contributes a capability, explains a mechanism, lowers cost, or improves scaling. Carry the central contribution through the abstract, introduction, experiments, and conclusion.
- Retain supporting contributions that strengthen the argument. Remove setup that neither motivates the work nor helps readers interpret it.

### Metrics and experiments

- Interpret metrics against the task, evaluation setup, and application. Keep evaluation criteria consistent when results are unfavorable.
- Report the actual trade-off. For example, if a benchmark gives 120 ms latency and 94% accuracy for the baseline, and 75 ms and 93% for the new method, present both measures under the same conditions.
- Use each experiment to answer a substantive question about whether a method works, what explains an advantage, whether a competing explanation holds, or where the result applies.
- Combine repeated results and move tangential material to the supplement. Preserve unfavorable results that change how the central conclusion should be read.
- Name the claim left open by missing evidence. If two systems differ in their caching strategy and model, the comparison leaves the separate contribution of caching unresolved.

### Handling unfavorable results

1. Determine whether the result changes the main conclusion or its interpretation.
2. State the evaluation conditions, metric, and outcome. If the cause is unknown, leave it open.
3. Narrow or withdraw unsupported claims. Keep a local observation tied to the conditions where it arose.
4. Place the limitation with the relevant method or result. Carry essential qualifications into the abstract or conclusion.

### Manuscript review and submission

- Distinguish demonstrated problems, questions needing verification, and optional experiments. Prioritize issues that affect the central argument or how readers interpret it.
- Before submission, narrow claims to the evidence, remove generic self-criticism and repeated limitations, and check that the central contribution is visible throughout.
