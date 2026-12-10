# Repository coding workflow

## Branch setup

Before making code changes for a new plan or issue:

1. Inspect the worktree with `git status --short --branch`.
2. If the worktree has changes, stop and ask the user what to do. Do not
   silently stash, reset, clean, commit, or overwrite those changes.
3. If the current branch is an existing `feature/*` branch for the active
   plan, continue working on that branch. Do not create another branch for
   follow-up requests, fixes, or verification related to the same plan.
4. For a new plan from `main`, update the base branch and create a branch:

   ```sh
   git fetch origin main
   git switch main
   git pull --ff-only origin main
   git switch -c feature/<plan-name>
   ```

5. Derive `<plan-name>` from the GitHub issue or plan title using a lowercase
   kebab-case slug. Preserve meaningful issue numbers and remove brackets and
   punctuation.
6. If the requested plan does not match the current feature branch, or the
   intended branch already exists, ask the user before switching or reusing a
   branch.

Never create a new branch merely because the user sent a follow-up message.

## Historical context

GitHub issues are the source of truth for prior plans, decisions, and
outcomes. Use them as focused context when it can affect the current change,
not as a reason to load unrelated project history. When reviewing a relevant
historical issue, check both the issue description and its comments.

When working on an unfamiliar or non-obvious area:

1. Inspect recent history for the relevant files with `git log --follow --
   <path>` and `git blame <path>`.
2. Look for GitHub issue numbers in commit messages, pull requests, comments,
   TODOs, and code references.
3. Read the linked issue and relevant comments when the code contains an
   unusual behavior, workaround, compatibility constraint, deferred decision,
   or TODO—or when the current request may change an earlier decision.
4. Preserve prior decisions unless the user explicitly changes them.
5. Record meaningful new decisions, changed scope, and outcomes in the
   related GitHub issue, usually as an issue comment. Do not record routine
   implementation details or every intermediate step.

Do not search or summarize unrelated historical issues. Do not add issue
references to code comments unless they explain a non-obvious constraint.

## Commit policy

Never push or commit unless the user explicitly asks.

When the user authorizes a commit for plan-based work, every commit message
must use this format:

```text
Plan for this commit: <exact plan name>
    <brief description of what this commit does>
```

The plan for this commit is found in GitHub under the exact plan title provided
by the user; look there for context. Keep the plan name unchanged. Examples of
plan names:

```text
001-002-go-backend-setup
002-001-boards-create-table-and-seed-data
```

If no plan title is known, ask the user before committing. Commits unrelated to
a documented plan may omit a plan label.

## Pull request policy

When the user asks to push or publish plan-based work:

1. Push the active feature branch to `origin`.
2. If no pull request exists for the branch, create a draft pull request
   targeting `main`.
3. Use the exact plan title for the pull request title when the work comes from
   a documented plan.
4. Include a description of the committed changes, validation performed, and
   any unapplied or deferred work.
5. Link the pull request to its relevant GitHub issue. Use `Closes #<number>`
   when the plan is complete; use `Refs #<number>` when further work remains.
6. Do not mark the pull request ready for review unless the user explicitly
   requests that.

If the branch already has a pull request, update or verify that pull request
instead of creating a duplicate.

## Completion

Update the linked issue's Progress checkboxes as the plan advances. Check only
work that is complete and verified; leave incomplete or unverified items
unchecked.

Report the active branch before implementation and include validation results
when handing work back to the user.
