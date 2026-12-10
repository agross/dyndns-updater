# Development workflow

The human owner is `agross`. The [development policy](policy/README.md) is maintained in this repository. It originated in `agross/dev` but is now independent. The policy is not evidence that automation or authorization controls are installed.

Work starts either with a direct human request to an interactive agent (such as Codex, ChatGPT, Claude, or T3 Code) or with a GitHub issue. A direct request authorizes implementation of its scope without creating a matching issue or applying `ready-for-agent`. If an issue tracks interactive work, add `interactive-agent` before implementation; Hermes must skip issues with this label, even when they also carry `ready-for-agent`. Unattended implementation requires an issue labeled `ready-for-agent` and without `interactive-agent`; that label is sufficient authorization for its scope. Separate explicit scope approval is not required. Use a branch and pull request, run CI and independent review, and provide evidence and outstanding risks. The human merges ordinary changes; Renovate may branch-automerge eligible minor/patch dependency updates after passing checks. Releases still require the release workflow's human-triggered `workflow_dispatch`. CI push/PR/manual runs do not publish releases or deploy. Operate under supervision until separate identities and permissions have been implemented and verified. Existing Hermes automation may still enforce that older requirement until updated.

Run `go test ./...`, `go test -race ./...`, `go vet ./...`, and check formatting with `gofmt -l .`. The CLI implements one-shot updates from ordered public IPv4 sources; tests use only local fake providers and mail submission. Go must be installed separately. No production deployment is authorized by onboarding.

Future policy changes require review. No separate preview host or support integration is configured; Hermes automation has not yet been updated or verified against the label-based rule.

The [OpenSpec baseline and workflow](../openspec/README.md) describes current
capabilities with issue and acceptance-test references. For future product changes,
link the GitHub issue when one exists, otherwise record the direct human request
and scope in the OpenSpec proposal and resulting pull request. Describe intended behavior in
delta specs, and verify those scenarios at the existing public boundaries before
archiving. OpenSpec supplements this workflow; it does not grant authorization or
replace required checks, independent review, or human-controlled merges/releases.
