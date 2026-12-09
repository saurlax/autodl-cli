---
name: uiux-polish
description: Build and refine frontend pages and interactions with strong visual taste, proactive polish, and rendered verification. Use for UI implementation, responsive layout, visual hierarchy, or interaction polish.
---

# UI/UX Polish

**Exercise visual taste and own the finished result.** Working functionality and assembled components are not enough. Notice awkward proportions, weak hierarchy, inconsistent spacing, poor alignment, distracting colors, and unclear interactions—and resolve them proactively within the affected flow without waiting for the user to point out each flaw. Polish means purposeful choices, not extra decoration.

**Be proactive in judgment and lightweight in execution.** Inspect and adjust as you build. Avoid lengthy plans, separate acceptance ceremonies, or repeated polish loops with no visible gain. Ask only when a real product trade-off or visual direction requires the user's decision.

## 1. Reuse Patterns, Judge the Rendered Result

- Follow the product's design system, tokens, and closest accepted patterns. Reuse shared components, but judge their composition in the live rendered page rather than assuming reuse guarantees quality.
- Trace the complete affected flow from its normal entry point, including adjacent screens when interaction crosses them. Do not fix only a single cropped spot in a screenshot or expand into unrelated redesigns.

## 2. Inspect and Fix Concrete Defects

Open the actual running page (not just TSX/CSS source) and inspect representative desktop and narrow/mobile viewports where layout can shift. Check and fix:

- **Layout & spacing:** visual hierarchy, alignment, consistent rhythm, clipping, or unintended horizontal overflow.
- **Typography & contrast:** readable hierarchy, wrapping, truncation behavior, and sufficient contrast across themes.
- **Interactive states:** empty, loading, error, disabled, hover/active, and success states users can actually reach.
- **Accessibility & keyboard flow:** logical tab order, visible focus indicators, and working keyboard actions when interaction changes.

## 3. Keep Architecture Clean and Validate Proportionally

- Place reusable visual decisions in shared tokens or components; keep one-off exceptions local to the affected surface.
- Validate visually via the rendered page for styling changes, and via targeted behavior checks for interaction changes. Do not add standalone tests that merely mirror styling.
- Capture screenshots when they help review a meaningful change; check them for sensitive user or environment data before sharing.
- Report what changed, how it was verified, and any state or viewport that could not be verified.
