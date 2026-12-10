# Notifications

## Purpose

Report meaningful profile transitions through durable, at-least-once local mail
submission. This is a retrospective baseline; see [provenance](../../README.md).

## Requirements

### Requirement: Notify meaningful transitions in one all-profile summary

The updater SHALL queue one all-profile summary on successful recorded-address
changes (including first confirmation) or entry/exit of detection/provider
failure. No-ops, same-address refreshes, persistent/changed errors, and source
failures followed by discovery success SHALL NOT trigger mail. Detection
exhaustion SHALL persist failure; recovery SHALL require strict provider
success. Invalid configuration SHALL NOT submit mail.

#### Scenario: Failure changes without recovery

- **GIVEN** a profile already reported as failing
- **WHEN** another invocation encounters a different provider or detection error
- **THEN** no new failure-transition summary is created for that change alone
- **AND** pending summaries remain eligible for delivery

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#3](https://github.com/agross/dyndns-updater/issues/3),
[#34](https://github.com/agross/dyndns-updater/issues/34). Acceptance:
`TestFailureTransitionsAndIndependentProfiles` in
[journeys_test.go](../../../journeys_test.go),
`TestCLIDiscoveryExhaustionDurability` in
[discovery_validation_test.go](../../../discovery_validation_test.go).

### Requirement: Render exact validated profile names and supported statuses

New summaries SHALL use sorted exact validated names plus `: ` and controlled
status without added quoting or escape decoding. Names SHALL NOT become headers.
Valid legacy/current queued bodies SHALL retry byte-for-byte in order.
Validation SHALL reject arbitrary statuses, unsafe names, injected lines, and
malformed content, including for names with quotes, backslashes, or `: `.

#### Scenario: Pending legacy and current bodies coexist

- **GIVEN** valid quoted legacy, timestamp-free, and current summaries in one
  queue
- **WHEN** mail submission succeeds after a prior failure
- **THEN** all bodies are delivered unchanged in queue order
- **AND** new summaries use literal validated names without rewriting older ones

##### Evidence

Sources: [#17](https://github.com/agross/dyndns-updater/issues/17),
[#22](https://github.com/agross/dyndns-updater/issues/22). Acceptance:
`TestCLINotificationNamesAndRestart`, `TestCLINotificationPendingCompatibility`,
`TestCLIRejectMalformedNotificationNames` in
[notification_names_test.go](../../../notification_names_test.go).

### Requirement: Persist summary generation time once

New summaries SHALL begin `Summary generated at: TIME` in UTC RFC 3339,
describing creation, not provider event/delivery. Body/time SHALL persist before
submission and remain unchanged on retry. Interrupted intent without a body
SHALL use reconstruction time without inventing event time. Valid timestamp-free
pending bodies SHALL remain unchanged; malformed, duplicate, or misplaced
timestamps SHALL fail validation.

#### Scenario: Retry preserves a timestamp across a delayed submission

- **GIVEN** a persisted timestamped summary whose first submission fails
- **WHEN** a later invocation retries it
- **THEN** its timestamp and complete body remain byte-identical

##### Evidence

Source: [#24](https://github.com/agross/dyndns-updater/issues/24). Acceptance:
`TestCLINotificationGenerationTime` in
[notification_time_test.go](../../../notification_time_test.go),
`TestCLIRejectMalformedNotificationNames` in
[notification_names_test.go](../../../notification_names_test.go).

### Requirement: Checkpoint notification intent and submit at least once

Outcomes and notification intent SHALL checkpoint together. Bodies SHALL persist
before sendmail and leave the queue only after successful submission and
persistence. Submission failure SHALL exit nonzero and retain ordered retries
without needless provider repeats. A crash between MTA acceptance and persisted
acknowledgement MAY duplicate mail. Local acceptance SHALL NOT prove final
delivery.

#### Scenario: Process dies after MTA acceptance

- **WHEN** the local MTA accepts a summary and the process dies before recording
  acknowledgement
- **THEN** restart retries the same persisted body, accepting possible duplicate
  delivery
- **AND** the queue is not silently discarded

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2). Acceptance:
`TestPendingMailAndCrashBoundary` in
[journeys_test.go](../../../journeys_test.go),
`TestKilledAfterLocalMailAcceptanceRetries` in
[crash_test.go](../../../crash_test.go),
`TestInterruptedLaterProfileKeepsEarlierSuccess` in
[checkpoint_test.go](../../../checkpoint_test.go).

### Requirement: Submit safely through the configured local sendmail

Mail SHALL execute directly, without a shell, with configured
timeout/path/recipient. Arguments SHALL be `-oi`, `--`, recipient; configured
sender_name SHALL insert `-F` and its literal value as separate arguments before
`--`. No application From header, envelope override, hostname substitution, or
templating SHALL be added. MTA SHALL control sender identity/delivery; its
output SHALL NOT enter diagnostics.

#### Scenario: Sender contains shell-like or template-like text

- **WHEN** a valid literal sender contains spaces, quotes, Unicode, percent
  signs, or template text
- **THEN** it is passed unchanged as one full-name argument without shell
  interpretation or substitution

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#30](https://github.com/agross/dyndns-updater/issues/30). Acceptance:
`TestBuiltCLISenderName` in [sender_test.go](../../../sender_test.go),
`TestBuiltCLIWithLocalSendmail` in [process_test.go](../../../process_test.go).

### Requirement: Validate sender names independently of delivery state

Omitted or YAML-null `sender_name` SHALL retain default submission. Explicit
empty, whitespace-only, option-like, Unicode control/format, and line/paragraph
separator values SHALL fail configuration validation before side effects.
Changing the sender SHALL NOT change profile identity, confirmations,
notification triggers, or persisted bodies. Pending mail SHALL use the current
sender setting per attempt.

#### Scenario: Change sender while mail remains queued

- **GIVEN** a valid summary pending after failed submission
- **WHEN** sender_name changes before the next invocation
- **THEN** retry uses the new sender argument with the original body and queue
  order
- **AND** no redundant provider update or new notification is caused by that
  edit

##### Evidence

Source: [#30](https://github.com/agross/dyndns-updater/issues/30). Acceptance:
`TestCLIRejectUnsafeSenderName`, `TestBuiltCLISenderName` in
[sender_test.go](../../../sender_test.go).
