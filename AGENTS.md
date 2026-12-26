# Scholar Corpus agent instructions

## AI development and review

One continuing owner session handles implementation, debugging, tests and PR preparation. Check the branch, worktree, remote and open PRs first. Keep one writer per branch and preserve unrelated work.

| Task | Model or owner | Budget |
|---|---|---|
| Implementation and fixes | GPT-6.1 Terra, medium | One owner per repository |
| Independent small check, fixture or documentation task | Luna low or Terra low | Optional, one helper at a time |
| Independent review of a ready code PR | Manager assigns GPT-6.2 Sol, high | One read-only pass per PR |
| Final review, merge and verification | Manager | Documentation-only PRs go directly to Manager |

Select models explicitly. Use ordinary tools for deterministic checks. Skip helpers when direct work is cheaper. No Astra, recursive delegation, competing implementations, automatic upgrades or model calls from CI. If a helper is unavailable, continue on Terra. Report an unavailable reviewer to Manager. These are workflow instructions, not an enforced quota.

### From task to handoff

1. State one observable outcome, acceptance test, files in scope and stopping point. Reuse existing plans. Work on a short-lived branch from current main.
2. For behavior changes, demonstrate the failure first. Make the smallest change and run focused checks. After two unsuccessful attempts at the same blocker, send Manager the failure and a specific question. Avoid repeated full suites and unnecessary context.
3. Use synthetic or redistributable fixtures with documented provenance. Keep private research content, identifying paths, credentials and local binaries out of Git, model prompts and CI logs. Stage explicit paths and inspect the staged diff.
4. Run the applicable repository checks before handoff. Report actual commands, results and skipped checks. With authorization, push only the feature branch and open a focused PR. The implementing session cannot approve, merge, publish a release or push directly to main.
5. Send Manager the PR URL, base and head SHAs, scope, tests, CI link, remaining risks and requested decision. Use the authorized Manager thread when available. Otherwise leave the handoff in the session's final response. Avoid repeated polling.

For Corpus changes, check source identity, record retention, parser diagnostics, matching determinism, conflicts and candidate limits. Preserve the offline library boundary. Format changed Go files, run go test ./... and go vet ./..., and run race checks where supported.

### Decision

Manager checks the scope, head and CI before assigning the independent code review. Supply the diff, relevant contract and test evidence. Request a recommendation and reproducible findings with severity, file and line, impact and the smallest regression test. The reviewer cannot edit or publish.

Terra fixes confirmed issues on the same branch. Manager reviews the delta and fresh checks at the new head. Do not reuse stale approval or repeat the larger-model review. Escalate unresolved risks to Manager. For documentation-only changes, Manager reviews the diff and checks links.

Manager alone makes the final review and merge decision. Verify the exact PR head, required checks and unresolved findings before merging. Verify main afterwards and report the merge SHA and any failures. Consult Mouadh before changing product scope, licensing, public visibility or destructive data behavior.
