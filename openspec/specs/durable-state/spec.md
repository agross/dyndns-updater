# Durable state

## Purpose

Keep confirmed provider outcomes, retry restrictions, and notification intent
trustworthy across invocations and interruptions. This is a retrospective
baseline; see [provenance](../../README.md).

## Requirements

### Requirement: Update only when confirmation requires it

Updates SHALL be due for missing confirmation, changed address/destination,
refresh expiry, or outstanding failure, subject to retry restrictions. Only
strict acceptance SHALL advance confirmation. Failure SHALL retain valid prior
confirmation; destination changes SHALL invalidate old confirmation. Only the
requested address SHALL be recorded; an address changing during the request
SHALL be detected next invocation.

#### Scenario: Failed changed-address update preserves success

- **GIVEN** an existing confirmed address and timestamp
- **WHEN** detection finds a different address and the provider rejects the
  update
- **THEN** the old confirmation remains and failure/retry intent is persisted

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#37](https://github.com/agross/dyndns-updater/issues/37). Acceptance:
`TestUpdateJourney` in [update_test.go](../../../update_test.go),
`TestAddressChangeDuringUpdate` in
[journeys_test.go](../../../journeys_test.go),
`TestCLISourceIndependentDestinationChanges` in
[source_identity_edges_test.go](../../../source_identity_edges_test.go).

### Requirement: Separate discovery settings from confirmation identity

State SHALL use exact profile names. Confirmation identity SHALL distinguish
provider, target, and endpoint, excluding sources. Source additions, removals,
replacements, reordering, or method changes SHALL retain
same-destination/address success and refresh time. Credential rotation SHALL
retain confirmation while allowing intervention correction. Source-only no-ops
SHALL NOT request updates, trigger mail, release restrictions, or clear failure.

#### Scenario: Change discovery method before refresh

- **GIVEN** a successful web-discovered confirmation with no outstanding failure
- **WHEN** sources switch to an interface detecting the same address before
  refresh
- **THEN** discovery runs but no provider update or new notification occurs
- **AND** the confirmed address and original confirmation time remain unchanged

##### Evidence

Source: [#37](https://github.com/agross/dyndns-updater/issues/37), superseding
#2/#3's source identity rules. Acceptance: `TestCLISourceOnlyConfirmation` in
[source_identity_test.go](../../../source_identity_test.go),
`TestCLISourceEditChangedAddressStrictAcceptance` in
[source_identity_edges_test.go](../../../source_identity_edges_test.go),
`TestBuiltCLISourceEditQueuedMail` in
[source_identity_process_test.go](../../../source_identity_process_test.go).

### Requirement: Transition legacy identity without trusting opaque mismatches

New identities SHALL be version-tagged. Legacy source-dependent or
single-interface identities SHALL be verified before reusing confirmation;
unverifiable identities SHALL require fresh strict acceptance subject to
restrictions. Legacy intervention keys SHALL transition without unlocking
unchanged credentials. Shared deSEC/active HE deadlines and queued mail SHALL
remain unchanged. Confirmation reuse SHALL NOT clear failure.

#### Scenario: Sources edited during legacy upgrade

- **GIVEN** an opaque legacy identity that cannot verify the current destination
- **WHEN** the current configuration also changes sources
- **THEN** no old confirmation suppresses a required provider update
- **AND** a surviving provider restriction can still prevent that update
- **AND** subsequent source-only edits after strict confirmation no longer force
  reconfirmation

##### Evidence

Source: [#37](https://github.com/agross/dyndns-updater/issues/37). Acceptance:
`TestCLILegacySourceConfirmation`, `TestCLILegacySourceIntervention` in
[source_identity_test.go](../../../source_identity_test.go),
`TestCLILegacyUnverifiedRejected`, `TestCLILegacyInterventionDetectionFailure`,
`TestCLILegacySharedDeadline`, `TestCLILegacyProviderDeadlines` in
[source_identity_edges_test.go](../../../source_identity_edges_test.go).

### Requirement: Serialize complete invocations using a stable lock

The updater SHALL hold an exclusive advisory lock on a separate `<state>.lock`
file across state loading, cleanup, provider work, notifications, and
persistence. Overlapping invocations SHALL wait. Normal exit or process
termination SHALL release the kernel lock. The lock file SHALL remain; its
existence SHALL NOT be treated as a stale/busy indicator or require deletion.
The state directory SHALL already exist and be writable for manual CLI
operation.

#### Scenario: Killed lock holder does not require cleanup

- **GIVEN** one process holding the lock and another waiting
- **WHEN** the holder is killed
- **THEN** the waiting process can proceed using the same stable lock file
- **AND** no manual lock-file removal is necessary

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2),
[locking decision](../../../docs/adr/0001-state-locking.md). Acceptance:
`TestConcurrentCLIAndKilledLockHolder`, `TestBuiltCLIWithLocalSendmail` in
[process_test.go](../../../process_test.go).

### Requirement: Persist private atomic checkpoints and reject invalid state

State SHALL retain outcomes, hashed identity, retry state, and mail
intent/content without credentials. Intervention keys SHALL use random salt and
one-way SHA-256. Mode SHALL be `0600`; replacement SHALL be atomic and fsynced
with its parent. Provider outcomes and detection failures SHALL checkpoint
before later profiles. Invalid/unreadable/unsupported/over-8-MiB input SHALL
fail before provider/mail activity without replacement; oversized output SHALL
preserve prior state.

#### Scenario: Interrupted later profile retains earlier success

- **WHEN** a process is killed after one profile's successful checkpoint while a
  later request is blocked
- **THEN** restart retains the earlier confirmation and durable notification
  intent
- **AND** it need not repeat that already-confirmed update before refresh

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#16](https://github.com/agross/dyndns-updater/issues/16),
[#23 rejection](https://github.com/agross/dyndns-updater/issues/23#issuecomment-6697360759).
Acceptance: `TestStateContainsNoCredentials`, `TestIdentityAndCorruptState` in
[journeys_test.go](../../../journeys_test.go),
`TestCLIInvalidRetryStatePreserved` in
[provider_retry_test.go](../../../provider_retry_test.go),
`TestCLIUnsafeStatePreserved` in [names_test.go](../../../names_test.go),
`TestInterruptedLaterProfileKeepsEarlierSuccess` in
[checkpoint_test.go](../../../checkpoint_test.go).

### Requirement: Reconcile removed profiles without losing queued mail

After validating configuration/state, cleanup SHALL remove absent names under
lock and persist even on no-ops/failures. Configured names SHALL retain state.
Cleanup SHALL NOT change provider records or trigger mail. Renamed or restored
names after persisted absence SHALL need fresh acceptance. Queued bodies SHALL
retry unchanged in order; interrupted intent SHALL summarize current profiles.
Invalid input SHALL prevent cleanup.

#### Scenario: Restore a removed name before refresh

- **GIVEN** a run has persisted the absence of a formerly confirmed profile
- **WHEN** that name returns with the same destination and address before the
  old refresh deadline
- **THEN** the updater requires fresh strict provider acceptance
- **AND** removal and restoration between invocations alone do not record an
  absence

##### Evidence

Source: [#15](https://github.com/agross/dyndns-updater/issues/15). Acceptance:
`TestCLIProfileCleanup`, `TestCLIRenamedProfileRequiresSuccess`,
`TestCLICleanupPreservesQueuedMailAndIntent`,
`TestCLICleanupRejectsInvalidInputsWithoutWrites`,
`TestBuiltCLICleanupRetriesRemovedProfileMail` in
[cleanup_test.go](../../../cleanup_test.go).

### Requirement: Missing state forces fresh work

Missing state SHALL start without confirmations or retry restrictions, requiring
fresh provider acceptance. Removing a profile SHALL also remove its retry state,
while copies of shared deadlines on retained profiles SHALL survive. State
removal is an explicit reset, not automatic recovery from corruption or a
throttling workaround.

#### Scenario: Missing file does not imply provider confirmation

- **WHEN** an invocation starts with no state file and detects an address
- **THEN** it attempts a fresh update and records confirmation only after strict
  acceptance

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#16](https://github.com/agross/dyndns-updater/issues/16). Acceptance:
`TestUpdateJourney` in [update_test.go](../../../update_test.go),
`TestCLIInterventionRecovery`, `TestCLISharedDeSECRateLimit` in
[provider_retry_test.go](../../../provider_retry_test.go).
