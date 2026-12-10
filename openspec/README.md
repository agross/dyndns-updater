# OpenSpec baseline and workflow

These specifications were reconstructed on 2026-12-10 from completed work, at
Git revision `9afc5f8df87860fbaca6772a07e03cc7cacc5f28`. They describe the
current intended contracts; they are not evidence that OpenSpec plans existed
before implementation. Adoption is tracked in
[#44](https://github.com/agross/dyndns-updater/issues/44).

## Reading the baseline

`specs/<capability>/spec.md` contains requirements and observable scenarios.
Each requirement identifies source issues and existing acceptance tests. Those
links provide traceability, not a claim that every clause has an independent
automated assertion. [TESTING.md](../TESTING.md) explains the test journeys and
limitations; [README.md](../README.md) remains the operator guide. Provider
evidence and project-specific choices remain in
[provider contracts](../docs/provider-contracts.md).

| Capability                                             | Scope                                                             | Source issues         |
| ------------------------------------------------------ | ----------------------------------------------------------------- | --------------------- |
| [configuration](specs/configuration/spec.md)           | YAML validation, names, defaults                                  | #2, #3, #17           |
| [address-discovery](specs/address-discovery/spec.md)   | Ordered public IPv4 detection                                     | #3                    |
| [fallback-dns](specs/fallback-dns/spec.md)             | Resolver policy and request budgets                               | #4, #3                |
| [provider-updates](specs/provider-updates/spec.md)     | Acceptance, independent outcomes, durable retry restrictions      | #2, #16, #34          |
| [durable-state](specs/durable-state/spec.md)           | Confirmation identity, persistence, locking, cleanup, transitions | #2, #15, #23, #37     |
| [notifications](specs/notifications/spec.md)           | Triggers, queue, timestamps, sender name                          | #2, #3, #22, #24, #30 |
| [diagnostics](specs/diagnostics/spec.md)               | Decisions, DNS traces, safe errors and exits                      | #2, #3, #32           |
| [delivery-workflows](specs/delivery-workflows/spec.md) | CI, downloadable builds, human-triggered release                  | #2, #9, #39           |

## Decisions reconciled during reconstruction

- #3 replaces #2's interface-only configuration and missing-interface
  notification suppression with ordered sources and durable detection-exhaustion
  failures.
- #37 replaces #2/#3's source-dependent confirmation identity. Source edits
  retain same-destination, same-address confirmation and the original refresh
  deadline.
- #34 replaces #16's assumed HE `abuse` acceptance with an unconfirmed failure
  and a durable 15-minute pause. The owner then removed legacy migration in
  [PR #35](https://github.com/agross/dyndns-updater/pull/35#discussion_r4501310997).
  The baseline rejects zero-deadline abuse records and historical
  assumed-success summaries, despite #34's original migration paragraph.
- #22 changes new notification names to literal text; #32 subsequently changes
  CLI prefixes too. #17/#22's older quoting instructions are not current
  behavior.
- [#23 was closed as not planned](https://github.com/agross/dyndns-updater/issues/23#issuecomment-6697360759).
  State remains private, not world-readable.
- Onboarding/triage-policy issues (#1, #6, #25) remain in the existing
  development policy. The dependency dashboard (#10) is not a product
  capability.

The baseline consolidates accepted issue decisions, PR scope adjustments,
current documentation, implementation, and existing tests. A future mismatch
between intended behavior and code must be recorded and resolved explicitly; do
not make an implementation defect normative by copying it into a spec.

## Future changes

1. Start with a direct human request or GitHub issue defining intent, acceptance
   criteria, and exclusions. Follow
   [development policy](../docs/development.md): interactive work needs no
   matching issue or `ready-for-agent` label. Apply `interactive-agent` to any
   tracking issue so Hermes skips it, even when `ready-for-agent` is also
   present. Unattended work requires `ready-for-agent` and absence of
   `interactive-agent`. OpenSpec does not replace authorization or human merges.
2. Use `/openspec-propose` to create a change linked to the issue when one
   exists; otherwise record the direct human request and scope in the proposal
   and resulting pull request. Put new or changed requirements in capability
   delta specs; capture design decisions and tasks there.
3. Review the intended scenarios before implementation. Use
   `/openspec-apply-change` and the existing CLI/provider HTTP boundaries for
   small red/green slices.
4. Run required checks and independent review. OpenSpec validation checks
   document structure; it does not prove implementation correctness or test
   coverage.
5. Use `/openspec-archive-change` after the change is complete and verified.
   Merge its delta specs into this baseline and retain the actual change
   artifacts.

No historical change directories were fabricated. `changes/` starts empty;
future changes can build on these capability specs without recreating old task
histories.

Inspect and validate the baseline with:

```sh
openspec list --specs
openspec validate --all --strict --no-interactive
```
