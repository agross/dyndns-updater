# Delivery workflows

## Purpose

Deliver checked binaries and safe test artifacts while retaining
human-controlled production releases. This is a retrospective baseline; see
[provenance](../../README.md).

## Requirements

### Requirement: Run aligned CI without duplicate branch-push runs

CI SHALL run on pull request updates and pushes to `main`, not separate pushes
to feature branches or tags. It SHALL check Go formatting, run vet, and run
tests with the race detector. Its reusable workflow SHALL accept the selected
release commit ref so publication tests the same resolved commit it builds.

#### Scenario: Push to a feature branch with an open PR

- **WHEN** a feature branch receives a push updating its pull request
- **THEN** the pull_request trigger provides CI without an additional
  feature-branch push run

##### Evidence

Source: [#9](https://github.com/agross/dyndns-updater/issues/9). Evidence:
[CI workflow](../../../.github/workflows/ci.yml),
[release workflow](../../../.github/workflows/release.yml). Acceptance:
configuration inspection and hosted run checks described in
[TESTING.md](../../../TESTING.md#ci-and-artifact-verification); no automated
hosted-trigger test is claimed.

### Requirement: Provide four independently downloadable PR builds

After checks pass, PR CI SHALL build Linux/macOS amd64/arm64 from the PR merge
commit. Each of four artifacts SHALL contain its target executable archive and
`checksums.txt`. Names SHALL include PR, platform, architecture, and Git's short
merge SHA; archives SHALL use `linux`/`darwin`. Artifacts SHALL expire after 14
days and retain archived executable mode. PR CI SHALL NOT release or deploy.

#### Scenario: Download one target without the others

- **WHEN** a tester downloads the Linux amd64 artifact from a successful PR run
- **THEN** it contains only its target archive and matching checksum manifest
- **AND** its names identify the checked-out merge SHA rather than assuming the
  PR head SHA

##### Evidence

Source: [#9](https://github.com/agross/dyndns-updater/issues/9),
[artifact contract](../../../README.md#try-a-pull-request-build). Evidence:
[CI workflow](../../../.github/workflows/ci.yml). Acceptance: build, download,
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

- **WHEN** a manual release selects a commit different from the existing version
  tag's commit
- **THEN** resolution fails before emitting a commit for CI or building a
  release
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
alone SHALL NOT publish.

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
