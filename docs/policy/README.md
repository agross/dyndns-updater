# Codex-led development workflow

This repository maintains its own development policy, originally derived from `agross/dev`. It is a policy and onboarding reference, not an installed automation system. No workflow automation, preview hosting, or production integration is configured by these documents.

For setup and the supervised pilot, see [Project onboarding](docs/onboarding.md).

## Confirmed decisions

- GitHub is the authoritative home for tracked work items, documentation, and pull requests. Intake includes new feature ideas, defects, support requests, and investigations. Interactive work may start from a direct human request without a matching issue.
- The human owner shapes feature priorities. A direct request to an interactive agent (such as Codex, ChatGPT, Claude, or T3 Code) authorizes implementation of the requested scope without an issue or `ready-for-agent` label. For unattended work, an issue labeled `ready-for-agent` authorizes implementation of its described scope; no separate explicit scope approval is required. Neither route authorizes an agent to merge, release, deploy to production, make a financial commitment, or change an account. The dependency-policy exception below permits Renovate branch automerge after passing checks.
- If an issue tracks interactive work, add `interactive-agent` before implementation. This label reserves the issue for the interactive agent: Hermes must exclude it from implementation pickup, including when `ready-for-agent` is also present. Do not add `ready-for-agent` merely to satisfy the interactive workflow. Handing work to Hermes requires removing `interactive-agent` and ensuring `ready-for-agent` is present after the interactive agent has stopped work.
- Record intended behavior, acceptance criteria, and exclusions in the issue, or in the conversation and resulting pull request for work without an issue. Escalate material scope changes and unclear requirements to the owner. Agents choose implementation details within the authorized scope.
- Codex may create small, isolated, clearly marked prototypes to help evaluate an idea. Prototypes must not change production or be merged, and there is no commitment to retain their code. Limit prototype work to one at a time and 30 minutes, with no production data or new paid infrastructure. At the limit, present findings and questions to the human.
- Prototype review should use hosted previews where possible and downloadable CI artifacts such as application packages where possible. Visual changes must include screenshots or short videos.
- Codex may automatically publish nonproduction previews using approved hosting with restricted access, synthetic data, no production credentials, and no new financial commitments. Previews are removed when their work item closes. If these conditions cannot be met, Codex provides CI artifacts and visual evidence instead. This is an explicit exception to the earlier blanket deployment prohibition, not permission to deploy to production. No preview has been deployed or configured.
- Initially, at most one implementation and one independent read-only investigation may be active. Implementation is capped at two hours per authorized topic or work item, and investigation at one hour, before stopping for the human's decision. There are no automatic budget resets and no new paid infrastructure without approval.
- The human ranks work priorities and selects topics for interactive work. Unattended agents select the highest-ranked eligible work item with the `ready-for-agent` label and without `interactive-agent`. Codex may propose reprioritization but may not replace the human's priorities or interrupt active implementation without approval.
- The human owner merges ordinary changes. Renovate may branch-automerge eligible minor/patch dependency updates after passing CI, following the adopted rechnungen policy. Codex supplies acceptance evidence, unresolved risks, and independent reviewer findings. Releases remain human-triggered through the release workflow's `workflow_dispatch`; CI runs do not publish releases. Installation and production deployment remain under human control.
- A defect brief records observed behavior, expected behavior, reproduction, the proposed change boundary, and the regression test. Keep it in the issue or, for interactive work without an issue, the conversation and resulting pull request. A direct human request or the unattended issue-label route above authorizes implementation. Changes to intended behavior are treated as feature proposals.
- Codex may perform up to three repair and independent review rounds within the authorized scope. Unresolved disagreements, failing checks after the allotted rounds, and material scope changes are escalated. The handoff before a human merge includes acceptance evidence, test results, review findings against the current commit, and remaining risks. Checks must not be weakened merely to obtain a passing result.
- Codex may send support responses autonomously rather than preparing drafts for routine human approval. Codex may explain published prices and existing invoices. Refunds, credits, discounts, purchases, subscription changes, and promises of compensation require the human's approval. This supersedes the earlier draft-only recommendation.
- Risky support behavior is not autonomous. Account changes are permitted only through explicitly approved procedures with identity verification. Permission grants, destructive changes, sensitive disclosures, and other risky actions require the human's approval. Access controls must never be bypassed. Permission to reply is not blanket authorization to change accounts or production data.
- For tracked work, actionable requests and blockers are recorded in GitHub, with a mention when the human's decision is needed. Interactive work without an issue records them in the conversation and resulting pull request. A daily digest and other notification schedules have not been approved.
- Suspected outages or data exposure trigger an immediate GitHub mention with impact, evidence, uncertainty, and a suggested action. Codex may continue safe, read-only investigation. It must not deploy, release, change production, or automatically interrupt active implementation.
- Codex must not deploy to production or automate production releases. This overrides the earlier proposal for an automated release executor and preauthorized automated incident mitigation. Nonproduction previews are the limited exception described above.
- No backup approver has been designated.

## Changes

This fork is maintained in this repository. Policy changes use pull requests and human-controlled merges. Complete a supervised pilot before enabling unattended work; the [onboarding guide](docs/onboarding.md) describes the remaining checks.

## Implementation work still required

- Reconcile and verify Hermes automation with `ready-for-agent` authorization and the `interactive-agent` exclusion, including issues carrying both labels.
- Configure scoped identities and permissions that enforce the agreed authority boundaries.
- Connect the selected application repositories, telemetry, support channel, CI, and approved preview hosting.
- Implement bounded work selection, time tracking, review retries, notification deduplication, and preview cleanup.
- Choose an application and work item for a pilot, then test normal and failure paths before enabling unattended operation.

These are future implementation tasks, not configured capabilities or permission to enable services.

## Documents

- [Project onboarding](docs/onboarding.md)
- [Glossary](CONTEXT.md)
- [GitHub as the system of record](docs/adr/0001-github-system-of-record.md)

No automation should be activated solely because these documents exist. Activation requires its own authorization.
