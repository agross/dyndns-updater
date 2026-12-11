# Delivery workflows

## Purpose

Deliver checked binaries and safe test artifacts while retaining
human-controlled production releases. See [provenance](../../README.md).

## Requirements

### Requirement: Run aligned CI without duplicate branch-push runs

CI SHALL check PR merge commits via `pull_request`, and branch HEADs on pushes
to `main` and `renovate/**`. Other branch pushes and tags SHALL NOT start CI.
Manual dispatch SHALL remain enabled. Checks SHALL include Go formatting, vet,
and race tests. Reusable CI SHALL accept the selected release commit ref so
publication tests the same resolved commit it builds.

#### Scenario: Fork pull request

- **WHEN** a fork pull request opens or updates
- **THEN** CI checks its merge into the target branch

#### Scenario: Push to a feature branch with an open PR

- **WHEN** a feature branch receives a push updating its pull request
- **THEN** a PR run checks its merge commit and builds test artifacts after checks pass
- **AND** no separate feature-branch push run starts

#### Scenario: Renovate fallback PR

- **WHEN** Renovate opens a fallback PR for its branch
- **THEN** its push run checks HEAD and its PR run checks the merge commit
- **AND** neither test job is skipped

##### Evidence

Source: [#9](https://github.com/agross/dyndns-updater/issues/9). Evidence:
[CI workflow](../../../.github/workflows/ci.yml),
[release workflow](../../../.github/workflows/release.yml). Acceptance:
configuration inspection and hosted run checks described in
[TESTING.md](../../../TESTING.md#ci-and-artifact-verification); no automated
hosted-trigger test is claimed.

### Requirement: Provide four independently downloadable PR builds

After checks pass, PR CI SHALL build Linux/macOS amd64/arm64 from the tested
merge commit. Each artifact SHALL contain its executable archive and
`checksums.txt` and identify PR, platform, architecture, and short merge SHA;
archives SHALL use `linux`/`darwin`. Artifacts SHALL expire after 14 days and
retain executable mode. Push, manual, and reusable release CI SHALL NOT upload
PR artifacts. Test builds SHALL NOT release or deploy.

#### Scenario: Runs outside pull requests

- **WHEN** CI runs for a push, manual dispatch, or a release
- **THEN** it uploads no PR artifacts
- **AND** the manual release workflow retains its normal release archives and checksums

#### Scenario: PR opens after a branch push

- **WHEN** a pull request opens or reopens without another push
- **THEN** the PR event starts merge-commit checks and creates artifacts after success

#### Scenario: Download one target without the others

- **WHEN** a tester downloads the Linux amd64 artifact from a successful PR run
- **THEN** it contains only its target archive and matching checksum manifest
- **AND** its names identify the tested merge commit SHA

##### Evidence

Source: [#9](https://github.com/agross/dyndns-updater/issues/9),
[artifact contract](../../../README.md#try-a-pull-request-build). Evidence:
[CI workflow](../../../.github/workflows/ci.yml). Acceptance:
`TestPRArtifactsWorkflow` in
[release_workflow_test.go](../../../cmd/dyndns-updater/release_workflow_test.go), plus build, download,
checksum, extraction, executable-mode, and matching-host help checks in
[TESTING.md](../../../TESTING.md#ci-and-artifact-verification).
Cross-compilation alone does not establish runtime compatibility on every
target.

### Requirement: Resolve and validate human-selected release inputs

Manual release SHALL require canonical `vMAJOR.MINOR.PATCH` and an optional
commit defaulting to `HEAD` at the repository default-branch tip. The revision
SHALL resolve to a reachable commit. Invalid, missing, option-like, or unmerged
revisions SHALL fail. Existing lightweight/annotated tags SHALL resolve to the
selected commit; conflicts SHALL fail before CI or publication without moving
tags.

#### Scenario: Existing version tag points elsewhere

- **WHEN** a release selects a commit different from the existing version tag's
  commit
- **THEN** resolution fails before emitting a commit for building a release
- **AND** the existing tag remains unchanged

##### Evidence

Source: [#39](https://github.com/agross/dyndns-updater/issues/39). Acceptance:
`TestReleaseWorkflowVersion`, `TestReleaseWorkflowResolve`,
`TestReleaseWorkflowTagResolutionAndPublish` in
[release_workflow_test.go](../../../release_workflow_test.go).

### Requirement: Publish only the commit that passed CI

The resolved commit SHA SHALL be passed to reusable CI and used by release
checkout. Publication SHALL depend on successful resolution and CI, producing
Linux/macOS amd64/arm64 executable archives and SHA-256 checksums. Release
creation SHALL target that checked-out SHA, allowing GitHub to create a missing
tag at it. Validation SHALL NOT trigger a real release. A default-branch push
alone SHALL NOT publish. Releases SHALL remain human-triggered through the
release workflow's `workflow_dispatch`.

#### Scenario: Human chooses an ancestor of the default branch

- **WHEN** the chosen ancestor resolves successfully and passes reusable CI
- **THEN** the release builds and targets that exact SHA, rather than a later
  branch tip
- **AND** a missing version tag is created only as part of release creation

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#9](https://github.com/agross/dyndns-updater/issues/9),
[#39](https://github.com/agross/dyndns-updater/issues/39). Acceptance:
`TestReleaseWorkflowTagResolutionAndPublish` in
[release_workflow_test.go](../../../release_workflow_test.go), workflow
dependency inspection in
[TESTING.md](../../../TESTING.md#ci-and-artifact-verification).

### Requirement: Maintain lockfiles and automerge checked dependency branches

Renovate SHALL follow rechnungen's general presets: weekly lockfile maintenance,
minor/patch branch automerge, stale-PR rebasing, vulnerability alerts, disabled
rate limiting, non-semantic commit subjects, and dependency labels. Major
updates SHALL remain reviewable PRs. Branch automerge SHALL require successful
checks; repository permissions and protection SHALL still apply.

#### Scenario: Renovate updates a branch without a PR

- **WHEN** Renovate pushes an eligible dependency update to `renovate/**`
- **THEN** push CI checks it before branch automerge
- **AND** the dependency branch publishes no release or PR artifacts
- **AND** its resulting main-branch push receives normal CI without publishing a release

##### Evidence

Source: direct human request to adopt rechnungen's Renovate and delivery policy.
Configuration: [Renovate](../../../renovate.json5),
[CI](../../../.github/workflows/ci.yml). CI dependency and event guards:
`TestReleaseWorkflowCIGate` in [release_workflow_test.go](../../../release_workflow_test.go).
Renovate configuration validation does not prove live branch-protection permissions.

### Requirement: Keep verification offline and installation explicit

Default tests SHALL use temporary files, local fakes, synthetic interface data,
controlled time where needed, and fake mail. They SHALL NOT contact live DNS
providers, public discovery/resolvers, or real mail. Build/test SHALL NOT
install hooks/timers. The systemd example SHALL invoke the one-shot CLI each
minute. Installation, live verification, gateway migration, and deployment SHALL
need separate authorization.

#### Scenario: Maintainer verifies release shell logic locally

- **WHEN** release workflow tests execute against temporary Git repositories and
  a fake gh executable
- **THEN** commit/tag behavior is exercised without creating a real tag or
  release on GitHub

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#3](https://github.com/agross/dyndns-updater/issues/3),
[#4](https://github.com/agross/dyndns-updater/issues/4). Evidence:
[TESTING.md](../../../TESTING.md),
[timer example](../../../examples/systemd/dyndns-updater.timer),
[interface hook](../../../examples/interface-up.sh). Acceptance:
`TestBuiltCLIWithLocalSendmail` in [process_test.go](../../../process_test.go),
`TestCLIFallbackDefaultsAndOverrides` in
[fallback_defaults_test.go](../../../fallback_defaults_test.go), and
test-fixture/workflow inspection. These do not prove live service compatibility.
