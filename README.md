# Octodeck

Octodeck is a keyboard-driven terminal app in Go for triaging GitHub issues and pull requests and investigating GitHub Actions failures. It’s currently in development.

I wanted a single place to switch repositories, update an issue or PR, and follow a failed check to its job logs. The navigation is inspired by k9s. Building Octodeck gives me a way to practice Go and work with AI coding agents while designing around the tasks people do in GitHub.

## Design decisions

- **Make repository switching easy to find.** Octodeck starts with the repository from your Git remote. Open `:repo` to browse or search your accessible repositories. The active repository stays visible so you can see where an action will apply.
- **Keep the list steady while you type.** Search and commands share a fixed input row, so opening either one leaves the list in place. The shortcut panel stays visible and shows actions for the current view.
- **Keep your place when you drill down.** The PR list keeps its selection when you open details, so you can return to the same row and continue browsing.

## Follow a failed check to its logs

1. Open `:repo` to choose a repository, then open `:pr` and find a pull request with a failing CI check.
2. Press `w` on that PR to see Actions runs for its current commit.
3. Open the run, select the failed job, and press Enter to read its logs. Use `/` to search the output and `n` or `N` to move between matches.
4. Back out through the workflow views to return to the PR list and continue triaging.

## What you can do

| Task | In Octodeck |
| --- | --- |
| Triage an issue or PR | Find an item, press Enter to read its details, and use `:assign` or `:labels` to update it. On issues, you can search by label and see linked PRs when GitHub provides them. |
| Review a PR’s status | Scan review and CI status in the PR list. Open the PR details or press `w` to see its workflow runs. |
| Investigate a failed run | Browse repository-wide runs with `:wf` or start from a PR. Open a run, select a job, and search its logs with `/`. |
