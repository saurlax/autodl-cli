---
name: commit-push-pr
description: Prepare focused Conventional Commits, push a branch, and open or update a GitHub pull request. Perform only the stages authorized by the user; a commit-only request does not include pushing or opening a PR. Use when asked to commit, push, or open/update a PR; use worktree-pr for isolated worktree setup.
---

# Commit, Push, and Pull Request

## Hard Guardrails

- Perform **only** the stages authorized by the user (`commit-only` ends after commit; `push-only` publishes an existing commit; opening a PR covers branch, commit, push, and PR creation). Merging, requesting reviews, creating issues, releasing, and deploying require explicit authorization.
- **Never** run `git add -A` or `git add .` blindly; stage explicit paths only.
- **Never** bypass hooks with `--no-verify`, create empty/duplicate commits, or add agent co-author trailers.
- **Never** force-push by default or push directly to a protected default branch.
- **Never** commit secrets, `.env` files, machine-specific configs, caches, logs, or temporary artifacts.
- **Never** silently substitute browser automation or raw APIs when `gh` is unavailable or unauthenticated; finish authorized local work and report the missing prerequisite.

## 1. Inspect and Prepare

- Run `git status --short --branch`, inspect staged/unstaged diffs and untracked files, and check `git remote -v`.
- When continuing a [worktree-pr](../worktree-pr/SKILL.md) task, stay in its worktree, branch, and PR base throughout this handoff; leave post-merge primary-checkout sync to `worktree-pr`.
- For a new PR (or when on a detached HEAD or protected/default branch), create a concise descriptive topic branch (e.g., `feat/<topic>`, `fix/<topic>`) following repository rules. Confirm materially ambiguous changes or destinations before publishing.
- For GitHub operations, verify target identity once per session/target:
  ```bash
  gh auth status --hostname <host>
  gh repo view --json nameWithOwner,url,defaultBranchRef
  ```

## 2. Validate and Commit

- Run the repository's applicable checks; reuse verified results while relevant inputs are unchanged. Do not start an independent [code-review](../code-review/SKILL.md) unless requested or required by the project's pre-push gate.
- Run `git diff --check` before staging. Stage explicit paths, then verify staged content:
  ```bash
  git diff --cached --check
  git diff --cached --stat
  ```
- Use an English Conventional Commit subject (`type(scope): imperative summary`, lowercase type, no trailing period, using the repository's type/scope rules). Add a body when rationale, compatibility impact, or migration steps matter.
- For multiline commit messages, pass `-F <tmpfile>` using a temporary file **outside the repository** (e.g., OS temp directory) and remove it afterward so it cannot be accidentally staged or break shell escaping.
- If a pre-commit hook modifies files, inspect the resulting diff, stage only intended changes, rerun affected checks, and preserve existing authorship.

## 3. Push

- Confirm remote, branch, and commit. For a new branch, push with upstream tracking:
  ```bash
  git push -u <remote> HEAD
  ```
- Use a normal push for fast-forward updates; inspect divergent remote history before integrating it.
- Rewrite published history only when the specific rewrite is explicitly authorized, using `--force-with-lease` against the expected remote ref. If a push result is uncertain, check the remote ref before retrying.
- Verify the remote head matches the intended commit.

## 4. Open or Update a PR

- Check for an existing open PR for the head/base before creating one:
  ```bash
  gh pr list --head <branch> --base <base> --state open --json number,url,state,isDraft,title
  ```
  Update the existing PR when present. Preserve draft state unless the user asks to change it.
- **PR Title:** Follow the repository's convention (defaulting to Conventional Commit format). Describe the observable outcome for users/integrators rather than internal edits or work-log phrasing:

  | Too vague or implementation-led | Outcome-led summary |
  | --- | --- |
  | refine media previews | preview linked images, audio, and video in conversations |
  | simplify proxy handling | allow proxied Web requests without local destination DNS |
  | align session logic | reject expired sessions on token refresh |

- **PR Body:** Read the base branch's PR template when present; preserve required headings, remove empty placeholders (such as bare `Closes #`), link related issues, and mark only verified checklist items (human-review checkboxes require evidence from the human author). If no template exists, use this compact fallback:
  ```markdown
  ## Summary
  - <Observable result, motivation, and material behavior or boundary changes>

  ## Validation
  - <Concrete verification performed and any material gap>
  ```
- For visual changes, attach representative screenshots when helpful or required; inspect them for sensitive data first and reuse existing attachment links on PR updates.
- Always pass multiline PR bodies via `--body-file <tmpfile>` from a temp file **outside the repository** and delete the temp file afterward. Before retrying an uncertain creation result, query open PRs again.
- Verify the PR URL, base, head, and draft state after publishing, and check `gh pr checks` once. Report CI as pending, passing, or failed; monitor or remediate only when requested, tying results to the exact pushed head SHA.

## 5. Report the Result

Report only the completed/requested stages:
- Branch and commit SHA
- Push destination (if pushed)
- PR URL, title, base <- head, and draft state (if opened/updated)
- Verification summary, current CI state, and any material blockers
