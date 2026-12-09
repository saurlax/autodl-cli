---
name: create-project
description: Bootstrap a new software project, including the local checkout, framework scaffold, reusable agent guidance/skills, README, and initial Git history. Use when asked to initialize a project or create a repository with starter code.
---

# Create a Project

## 1. Establish the Target

- Confirm repository name, owner, visibility, local directory, stack, and package manager. Apply the user's project directory conventions when no location is specified. Default a newly requested remote repository to `private` when visibility is unspecified.
- Check the target directory before scaffolding or cloning. For a requested remote, verify host, owner, and whether the repository already exists; reuse its checkout or clone it if needed. Inspect existing history and uncommitted work before modifying anything.
- Decide whether the requested outcome is local initialization, remote creation, or both. A local-only request stops before publishing. Keep hosting, DNS, deployment, and licensing within the requested scope.

## 2. Scaffold the Project

- Use the framework's supported initializer and official setup instructions.
- Install and wire in only the requested dependencies.
- Verify the normal entry point and run the relevant build or tests before moving on.

## 3. Install the Dotfiles Bundle

Install the bundle matching the user's preference (defaulting to the full bundle unless the user maintains skills globally and asks for `AGENTS.md`-only or a narrower subset):

1. Use the dotfiles source the user provides, or an available local checkout of [saurlax/dotfiles](https://github.com/saurlax/dotfiles). If no local checkout is available, retrieve one committed revision from the public repository and use that single revision for the whole bundle.
2. Copy the selected tracked files: `AGENTS.md`, `.gitattributes` (merge if one already exists), `.github/ISSUE_TEMPLATE/` and `.github/pull_request_template.md` (tailor component options and project-specific references to the target repository), selected skill directories under `.agents/skills/` (preserving `references/` and `assets/`), and `.agents/guides/` when included. Preserve relative paths between files.
3. Merge existing project instructions and preserve framework-managed blocks. Keep project-owned files intact and report any unresolved collision.
4. Verify the destination inventory against the source revision: every selected skill has its `SKILL.md` and supporting files, and local relative links resolve cleanly.

## 4. Write the README

- Use [the README template](assets/README.template.md). Replace all placeholders, omit inapplicable sections, and use the project's actual verified commands and prerequisites. Label planned features explicitly as planned.
- Keep the badge row strictly factual: include a CI badge only for an existing workflow, use GitHub's native workflow badge for GitHub Actions and Shields.io for other labels, remove rows for unavailable resources, and use URL-safe badge text.
- Verify badge destinations, README commands, and that no generated output, local config, or secrets are staged for commit.

## 5. Hand Off

- Create an initial Conventional Commit when the task calls for committed or published starter code. Use the existing default branch when extending a repository, or follow the user's branch convention (defaulting to `main`) for a new repository.
- For an authorized GitHub creation or push, verify the authenticated GitHub identity (`gh auth status`) before mutating the remote. Publish with the requested visibility while preserving existing remote history.
- Report the local path, verification results, and (if published) repository URL, visibility, branch, and remote commit SHA.
