# Diagnostics

## Purpose

Expose address detection, provider decisions, and failures without leaking
credentials or untrusted response content. This is a retrospective baseline; see
[provenance](../../README.md).

## Requirements

### Requirement: Explain decisions before provider requests

Traces SHALL show source index/selector, safe failures, detected IPv4, and
quoted interface where applicable. Before requests, log the reason: missing
confirmation, changed identity/address, previous failure, or due refresh. No-ops
SHALL state unchanged address and refresh not due; retry suppression SHALL be
explicit. Detection SHALL NOT imply confirmation. Operational traces SHALL stay
out of mail.

#### Scenario: Slow provider remains diagnosable

- **WHEN** a required update contacts a slow provider
- **THEN** the update reason has already been printed before the request
  completes

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#3](https://github.com/agross/dyndns-updater/issues/3),
[current operator contract](../../../README.md#notifications-and-exits).
Acceptance: `TestCLIUpdateDecisionTrace` in
[diagnostics_test.go](../../../diagnostics_test.go),
`TestCLIDiscoveryOrderedSources` in
[discovery_journey_test.go](../../../discovery_journey_test.go).

### Requirement: Use literal safe names and report each profile result once

CLI profile prefixes and final results SHALL use exact validated names without
added quotes or escaping, retaining rejection of unsafe names. Each final
profile result SHALL be printed once. Run-level errors SHALL use `[error]` and
remain visible alongside profile failures without duplicating them. Any profile
or mail error SHALL produce a nonzero overall exit, even with independent
successes.

#### Scenario: Provider and mail fail together

- **WHEN** a profile fails and a pending mail submission also fails
- **THEN** one final profile failure and a separate run-level mail error are
  visible
- **AND** the overall exit is nonzero

##### Evidence

Sources: [#32](https://github.com/agross/dyndns-updater/issues/32),
[#2](https://github.com/agross/dyndns-updater/issues/2). Acceptance:
`TestCLIProfileAndMailFailuresReportedOnce` in
[diagnostics_test.go](../../../diagnostics_test.go),
`TestCLINotificationNamesAndRestart` in
[notification_names_test.go](../../../notification_names_test.go),
`TestCLIFallbackResolutionTrace` in
[logging_journey_test.go](../../../logging_journey_test.go).

### Requirement: Trace actual fallback DNS outcomes in order

Failed system lookups, including empty/unusable answers, SHALL be logged with
profile and resolver. Each actual fallback attempt SHALL be logged in order,
followed by failure or usable-address resolution success. System DNS success
SHALL remain quiet. No unattempted resolver or post-timeout success SHALL be
reported. DNS success SHALL NOT imply provider acceptance. Diagnostics SHALL
remain attributable and safe when asynchronous lookups overlap cancellation.

#### Scenario: Deadline ends during a resolver attempt

- **WHEN** a request expires while a resolver lookup remains outstanding
- **THEN** the trace reports the safe failure for that attempted resolver
- **AND** reports neither a later unattempted resolver nor a late successful
  lookup

##### Evidence

Source: [#32](https://github.com/agross/dyndns-updater/issues/32). Acceptance:
`TestCLIDNSFailureDiagnostics`, `TestCLIDNSDeadlineDiagnostics`,
`TestCLISuccessfulDNSDoesNotLogFailure` in
[fallback_logging_test.go](../../../fallback_logging_test.go),
`TestCLIFallbackResolutionTrace` in
[logging_journey_test.go](../../../logging_journey_test.go).

### Requirement: Keep diagnostics actionable and credential-safe

Configuration errors SHALL identify the quoted attempted/default path without
content or raw parser errors. Lock-open errors SHALL identify the required state
directory. Diagnostics SHALL omit credentials, raw provider/network/MTA content,
DNS queries, and URLs/query contents. Numeric HTTP status MAY be shown. Retry
errors SHALL give controlled correction guidance or UTC deadlines.

#### Scenario: Configuration parser encounters secret-bearing content

- **WHEN** a configuration file cannot be parsed or validated
- **THEN** the error identifies the attempted path and controlled reason
- **AND** does not print the secret-bearing content or raw parser diagnostic

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#16](https://github.com/agross/dyndns-updater/issues/16),
[#32](https://github.com/agross/dyndns-updater/issues/32),
[current operator contract](../../../README.md#notifications-and-exits).
Acceptance: `TestCLIConfigurationFileDiagnostics`,
`TestCLIMissingStateDirectory` in
[diagnostics_test.go](../../../diagnostics_test.go),
`TestInvalidConfigDoesNotLeakOrMail` in
[journeys_test.go](../../../journeys_test.go), `TestBuiltCLISenderName` in
[sender_test.go](../../../sender_test.go).
