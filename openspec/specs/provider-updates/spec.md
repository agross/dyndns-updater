# Provider updates

## Purpose

Require strict provider acceptance and preserve independent outcomes and durable
retry policy. This is a retrospective baseline; see
[provenance](../../README.md).

## Requirements

### Requirement: Confirm deSEC IPv4 without changing IPv6

deSEC updates SHALL use HTTPS GET to `https://update.dedyn.io/` unless a valid
endpoint override is configured. Requests SHALL authenticate with
`Authorization: Token TOKEN` and query parameters `hostname=TARGET`,
`myipv4=ADDRESS`, and `myipv6=preserve`. Only HTTP 200 with exactly `good`,
allowing surrounding whitespace, SHALL confirm the requested address.
Credentials SHALL NOT enter query parameters.

#### Scenario: HTTP success contains a misleading body

- **WHEN** deSEC returns HTTP 200 with extra fields or contradictory
  success/error text
- **THEN** the update fails without advancing the confirmed address or timestamp

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2),
[provider evidence](../../../docs/provider-contracts.md). Acceptance:
`TestUpdateJourney` in [update_test.go](../../../update_test.go),
`TestRejectedResponsesAndTimeout` in
[journeys_test.go](../../../journeys_test.go).

### Requirement: Confirm Tunnelbroker only for the requested address

Tunnelbroker updates SHALL use HTTPS GET to
`https://ipv4.tunnelbroker.net/nic/update` unless overridden, HTTP Basic
authentication with username and tunnel Update Key, and `hostname=TUNNEL_ID`
plus `myip=ADDRESS`. Only HTTP 200 `good ADDRESS` or `nochg ADDRESS` with
exactly the requested IPv4, allowing surrounding whitespace, SHALL confirm
success.

#### Scenario: Provider confirms another address

- **WHEN** Tunnelbroker returns `good` or `nochg` with an address different from
  the request
- **THEN** the update fails without recording that response address as confirmed

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2),
[provider evidence](../../../docs/provider-contracts.md). Acceptance:
`TestFailureTransitionsAndIndependentProfiles`,
`TestRejectedResponsesAndTimeout` in
[journeys_test.go](../../../journeys_test.go).

### Requirement: Isolate outcomes and bound provider requests

Provider requests SHALL use verified TLS, no followed redirects, bounded
timeouts, and bodies limited to 4096 bytes when classification needs a body.
Transport, non-200, malformed, oversized, and unexpected responses SHALL fail
safely. A failed profile SHALL NOT discard independent successes. Unknown
responses SHALL be retried on later invocations without an invented
provider-specific delay. Provider rejection SHALL NOT restart address discovery.

#### Scenario: Unknown HE error receives no speculative cooldown

- **WHEN** HE returns an unverified token such as `badauth`, `nohost`, `dnserr`,
  or `911`
- **THEN** the profile fails, retains confirmation, and may retry next
  invocation
- **AND** no Dyn-specific timing rule is assigned to HE

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#16](https://github.com/agross/dyndns-updater/issues/16),
[#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestRejectedResponsesAndTimeout`,
`TestFailureTransitionsAndIndependentProfiles` in
[journeys_test.go](../../../journeys_test.go),
`TestCLIUnverifiedHEErrorsAreNotAssumedAccepted` in
[retry_edges_test.go](../../../retry_edges_test.go).

### Requirement: Persist deSEC intervention restrictions

deSEC HTTP 401, 400, and 404 SHALL respectively record authentication, hostname,
and domain intervention failures. Requests SHALL remain suppressed until
relevant credentials or destination identity change, or the profile state is
explicitly removed. Source edits, address changes, elapsed refresh, and restarts
SHALL NOT release these restrictions. Provider-side-only corrections SHALL
require an explicit state reset because they cannot be detected locally.

#### Scenario: Rotating credentials releases intervention

- **GIVEN** a profile blocked after deSEC HTTP 401
- **WHEN** only its token changes
- **THEN** a provider retry is allowed subject to any surviving shared
  rate-limit pause
- **AND** prior successful confirmation is not invalidated solely by credential
  rotation

##### Evidence

Sources: [#16](https://github.com/agross/dyndns-updater/issues/16),
[#37](https://github.com/agross/dyndns-updater/issues/37). Acceptance:
`TestCLIInterventionRecovery` in
[provider_retry_test.go](../../../provider_retry_test.go),
`TestBuiltCLIRetryRestrictionsSurviveRestart` in
[retry_edges_test.go](../../../retry_edges_test.go).

### Requirement: Share durable deSEC rate-limit deadlines

HTTP 429 SHALL persist an unconfirmed failure and UTC receipt-based deadline.
One valid nonnegative integer or HTTP-date Retry-After SHALL be preferred;
invalid/missing/duplicate values SHALL use two minutes. Zero/past values SHALL
allow next-run retry. Pending deSEC profiles in one state file SHALL share the
latest active deadline despite credential/destination edits. No-ops and HE SHALL
continue; copied deadlines SHALL survive removal of their origin.

#### Scenario: Missing Retry-After uses project fallback

- **WHEN** deSEC returns HTTP 429 without one valid Retry-After value
- **THEN** the updater persists receipt time plus two minutes
- **AND** later pending deSEC profiles in the same state file are suppressed
  until that deadline

#### Scenario: Deadline boundary permits retry

- **GIVEN** a persisted future rate-limit deadline
- **WHEN** an invocation occurs before that deadline
- **THEN** the restricted update is suppressed with a nonzero outcome
- **WHEN** an invocation occurs at or after the deadline
- **THEN** it may retry the current address

##### Evidence

Source: [#16](https://github.com/agross/dyndns-updater/issues/16). Acceptance:
`TestCLIDeSECRetryDeadline`, `TestCLISharedDeSECRateLimit` in
[provider_retry_test.go](../../../provider_retry_test.go),
`TestCLIRetryAfterEdges` in [retry_edges_test.go](../../../retry_edges_test.go).

##### Rationale: Intentional conservative blocking

[deSEC documents](https://desec.readthedocs.io/en/latest/rate-limits.html) both
per-domain dynDNS throttling and broader user/account limits. A 429 and its
Retry-After value do not provide a documented machine-readable identifier for
the limit's scope. Tokens and targets also do not reliably identify account
boundaries.

The shared pause is therefore an intentional client policy, not a claim that
deSEC applies every limit across all configured profiles. It favors avoiding
further potentially throttled requests over faster updates for unrelated domains
or accounts. Such profiles may wait unnecessarily until the persisted deadline;
already-successful no-op profiles and HE updates continue. The pause covers
deSEC profiles sharing one state file only, with no coordination across state
files or hosts. The owner reaffirmed this tradeoff during retrospective spec
exploration.

### Requirement: Treat HE abuse as unconfirmed with a durable 15-minute pause

HTTP 200 `abuse` (surrounding whitespace allowed) SHALL fail unconfirmed and
persist UTC receipt time plus 15 minutes. Restarts and
address/configuration/credential/refresh edits SHALL NOT bypass it. Suppression
SHALL retain the deadline, fail nonzero, and deduplicate mail. At expiry retry
the current address; repeated abuse SHALL renew the pause. Only strict success
SHALL clear failure and notify recovery. Explicit state removal retains reset
semantics.

#### Scenario: Abuse retains a prior confirmation without claiming recovery

- **GIVEN** a prior confirmed address and a newly detected address
- **WHEN** HE responds with `abuse` and later invocations occur before its
  deadline
- **THEN** the prior confirmation remains subject to normal destination
  invalidation rules
- **AND** no request is repeated or recovery claimed during the pause
- **AND** other profiles continue independently

##### Evidence

Source: [#34](https://github.com/agross/dyndns-updater/issues/34). Acceptance:
`TestCLIHEAbuseUnconfirmedAndFailing` in
[provider_retry_test.go](../../../provider_retry_test.go),
`TestCLIHEAbuseResumeConditions` in
[retry_edges_test.go](../../../retry_edges_test.go),
`TestCLIHEAbuseDeadlineJourney`, `TestBuiltCLIHEAbuseSurvivesRestart` in
[he_abuse_test.go](../../../he_abuse_test.go).

### Requirement: Reject unsupported legacy HE abuse state

Legacy zero-deadline HE abuse records and historical assumed-acceptance
summaries SHALL be rejected without modifying state or contacting
providers/mail. No legacy HE migration SHALL be attempted. This reflects the
owner's PR #35 scope adjustment over #34's original migration paragraph.

#### Scenario: Historical assumed acceptance cannot become confirmation

- **WHEN** state contains an HE abuse record with no nonzero retry deadline
- **THEN** the CLI fails and preserves the state bytes without external activity

##### Evidence

Source:
[PR #35 decision](https://github.com/agross/dyndns-updater/pull/35#discussion_r4501310997).
Acceptance: `TestCLIHEAbuseMalformedStatePreserved` in
[he_abuse_test.go](../../../he_abuse_test.go).
