# Address discovery

## Purpose

Select one public IPv4 candidate independently of strict provider confirmation.
This is a retrospective baseline; see [provenance](../../README.md).

## Requirements

### Requirement: Try sources sequentially on every invocation

The updater SHALL try each profile's sources in configured order on every
invocation, including otherwise unchanged or retry-restricted profiles. It SHALL
stop at the first valid public IPv4 address. A selected interface address SHALL
be validated before use; if non-public, discovery SHALL advance to the next
source rather than searching later interface addresses. `if` SHALL NOT bind
later traffic to that interface.

#### Scenario: Interface failure falls through

- **GIVEN** a missing interface or a non-public selected interface address
- **WHEN** a later web source supplies a public IPv4 address
- **THEN** that address ends discovery and later sources receive no request
- **AND** the earlier source failure does not itself fail the profile or trigger
  failure mail

##### Evidence

Source: [#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestCLIDiscoveryOrderedSources` in
[discovery_journey_test.go](../../../discovery_journey_test.go),
`TestCLISourceOnlyConfirmation` in
[source_identity_test.go](../../../source_identity_test.go).

### Requirement: Parse known services using their specified contracts

`web: ifconfig.me` SHALL use `https://ifconfig.me/ip` and `web: ipify` SHALL use
`https://api.ipify.org/`, both as plain text. `web: he` SHALL use
`https://checkip.dns.he.net/` and select the IPv4 immediately associated with
the unique visible `Your IP address is :` marker. Missing or ambiguous markers
SHALL fail; unrelated addresses SHALL NOT be selected.

#### Scenario: Unrelated HE page address is ignored

- **GIVEN** an HE HTML response containing unrelated IPv4 literals
- **WHEN** the unique visible marker identifies a different public IPv4 address
- **THEN** discovery selects only the marker-associated address

##### Evidence

Source: [#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestCLIDiscoveryNamedServices`, `TestCLIDiscoveryMixedNamedAndCustom` in
[discovery_named_test.go](../../../discovery_named_test.go).

### Requirement: Validate custom discovery and public IPv4 results

Custom `url` sources SHALL use HTTPS, except literal-loopback HTTP for tests,
and SHALL reject embedded credentials or fragments. They SHALL accept exactly
one IPv4 literal after trimming surrounding whitespace, regardless of hostname.
Prose, multiple addresses, HTML, JSON, and IPv6 SHALL fail. Every source SHALL
reject private, CGNAT, loopback, link-local, unspecified, multicast, broadcast,
documentation, benchmarking, and reserved IPv4 addresses.

#### Scenario: Known hostname does not change custom parsing

- **WHEN** a custom `url` endpoint returns HE-style HTML rather than plain IPv4
  text
- **THEN** that source fails and discovery tries the next configured source

##### Evidence

Source: [#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestCLIRejectSourceConfigurations`, `TestCLIDiscoveryInvalidResponsesFallback`
in [discovery_validation_test.go](../../../discovery_validation_test.go).

### Requirement: Bound and isolate web discovery requests

Each web source SHALL receive a fresh configured timeout shared by system DNS,
fallback DNS, connection, TLS, and response reading. Provider updates SHALL have
a separate timeout. Discovery SHALL use IPv4 connections, normal routing,
verified TLS, no followed redirects, and bodies limited to 64 KiB. Non-200
responses, oversized or invalid bodies, and network failures SHALL advance to
the next source. Provider credentials SHALL NOT be sent to discovery services.

#### Scenario: Timed-out source does not consume the next source's budget

- **GIVEN** two web sources with the configured timeout
- **WHEN** the first exhausts its request budget
- **THEN** the second receives a fresh budget and may succeed
- **AND** no resolver gets a new budget within either source's request

##### Evidence

Source: [#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestCLIDiscoveryHTTPFailuresAndBudgets` in
[discovery_limits_test.go](../../../discovery_limits_test.go),
`TestCLIDiscoverySharedDNSAndHTTPBudget` in
[discovery_dns_test.go](../../../discovery_dns_test.go).

### Requirement: Persist exhaustion as an independent unconfirmed failure

If every source fails, the updater SHALL send no provider update for that
profile, exit nonzero overall, retain its prior confirmation and provider
restrictions, checkpoint failure/notification intent, and continue other
profiles. Repeated failures SHALL be deduplicated and queued mail retried. Next
invocation SHALL retry detection without a discovery cooldown. Detection alone
SHALL NOT establish confirmation or clear failure. Provider rejection SHALL NOT
restart discovery.

#### Scenario: Discovery recovers while provider remains blocked

- **GIVEN** a failed profile with a durable provider pause
- **WHEN** discovery succeeds on the next invocation before the pause expires
- **THEN** no provider request is sent and no recovery is claimed
- **AND** other profiles can still confirm successfully

##### Evidence

Source: [#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestCLIDiscoveryExhaustionDurability` in
[discovery_validation_test.go](../../../discovery_validation_test.go),
`TestCLIDiscoveryExhaustionRetainsProviderPauses` in
[discovery_limits_test.go](../../../discovery_limits_test.go),
`TestBuiltCLIDiscoveryFailureMailRestart` in
[discovery_restart_test.go](../../../discovery_restart_test.go).
