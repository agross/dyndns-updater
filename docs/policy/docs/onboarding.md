# Project onboarding

This guide describes the supervised setup for this repository. The [project policy](../README.md) is maintained here; these documents do not install automation or prove that access controls are enforced.

## Work and authorization

Interactive agents (such as Codex, ChatGPT, Claude, and T3 Code) may implement a direct human request without creating a matching issue or applying `ready-for-agent`. Record intended behavior, acceptance criteria, and exclusions in the conversation and resulting pull request, or in an existing tracking issue. Add `interactive-agent` to any issue tracking interactive work before implementation; Hermes must skip it even if `ready-for-agent` is also present.

Unattended work requires a GitHub issue with `ready-for-agent` and without `interactive-agent`. Recheck both labels when starting or resuming unattended work. Stop unattended implementation if `ready-for-agent` is removed or `interactive-agent` is added. Escalate material scope changes or unclear requirements through either route. Hand work to Hermes only after the interactive agent stops, by removing `interactive-agent` and ensuring `ready-for-agent` is present. Neither route authorizes merging, production changes, financial commitments, or account changes.

Work on branches and open pull requests. Run CI and independent review against the current head; give the human acceptance evidence, checks, findings, and remaining risks. Limit repair and review to three rounds. The human merges and controls production releases.

## Access and integrations

Use separate scoped developer and reviewer identities. Require pull requests and CI, prevent force pushes, disable auto-merge, and enforce the human's merge and release authority outside agent instructions. Protect policy and workflow changes. Never give an unattended worker the human owner’s personal administrator token. Actions performed with the human’s credentials are not technically distinguishable from the human’s actions. Verify actual repository settings and test negative cases on a safe test branch or through a dry run; never test a boundary with a live production mutation; if identity or permission boundaries cannot be enforced, keep operation supervised and withhold broad credentials. Do not purchase upgrades without approval.

Verify webhook delivery, signature validation, event routing, and access scope before enabling automation. Verify that Hermes requires `ready-for-agent` and excludes `interactive-agent`, including issues carrying both labels; older Hermes skills may still enforce different rules. Do not treat the label as evidence that these controls exist.

Never check out untrusted pull-request code in a privileged job exposing write tokens or secrets. Keep production credentials out of untrusted CI and preview execution. Use synthetic data and disposable infrastructure. Grant telemetry read-only, bounded, and redacted access; enable support and previews only within their separately approved access and hosting boundaries. Clean up previews when work closes. Never use previews to deploy to production.

## Supervised pilot

Run one labeled work item through implementation, CI, independent review, human merge, and, where applicable, human-controlled release. Verify failure and revocation cases, budget and concurrency limits, review escalation, permissions, and preview cleanup where applicable. Limit prototypes to 30 minutes, implementations to two hours per work item, and independent investigations to one hour; stopping does not reset the budget. After three unsuccessful review rounds, escalate.

Do not enable unattended operation until its scope is separately authorized and durable work selection, deduplication, concurrency, budgets, cancellation, failure reporting, and identity boundaries are implemented and tested.
