# Fallback DNS

## Purpose

Recover from failed endpoint resolution while preserving request safety and
budgets. This is a retrospective baseline; see [provenance](../../README.md).

## Requirements

### Requirement: Validate explicit resolver policy

Omitted `fallback_dns` SHALL default to `1.1.1.1`, `8.8.8.8`, then `9.9.9.9`, on
port 53. An empty list SHALL disable fallback; a nonempty list SHALL replace
defaults. Entries SHALL be literal IPv4/IPv6 addresses, optionally with a port
from 1 through 65535. IPv6 with a port SHALL require brackets. Hostnames, zones,
and malformed entries SHALL be rejected across the entire list before side
effects. Resolver edits SHALL NOT invalidate provider confirmation identity.

#### Scenario: Explicit empty list disables all fallback resolvers

- **GIVEN** `fallback_dns: []` and a failed system lookup
- **WHEN** discovery or provider transport needs hostname resolution
- **THEN** no default resolver is contacted and the request fails through its
  normal failure path

##### Evidence

Source: [#4](https://github.com/agross/dyndns-updater/issues/4). Acceptance:
`TestCLIFallbackDefaultsAndOverrides` in
[fallback_defaults_test.go](../../../fallback_defaults_test.go),
`TestCLIInvalidFallbackBeforeSideEffects` in
[fallback_test.go](../../../fallback_test.go),
`TestCLIValidFallbackAddressSyntax` in
[fallback_limits_test.go](../../../fallback_limits_test.go).

### Requirement: Resolve system-first and fall back only on DNS failure

Endpoint hostnames SHALL use system DNS first, then ordered fallbacks only for
failed, negative, empty, or unusable resolution, until success or deadline.
Fallback SHALL use direct UDP/TCP as needed. Literal endpoints SHALL skip DNS.
Connection, TLS, HTTP, parsing, or provider failure after resolution SHALL NOT
trigger another resolver or replay an update. Discovery destinations SHALL
require IPv4.

#### Scenario: First fallback fails and a later one resolves

- **GIVEN** failed system resolution and two configured fallback resolvers
- **WHEN** the first fallback fails and the second returns usable addresses
  before expiry
- **THEN** the request proceeds using the resolved addresses without consulting
  later resolvers

##### Evidence

Sources: [#4](https://github.com/agross/dyndns-updater/issues/4),
[#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestCLIFallbackDNSOrderAndBoundaries`,
`TestCLIFallbackIPv6ResolverAndLiteralEndpoint` in
[fallback_journey_test.go](../../../fallback_journey_test.go),
`TestCLIDiscoveryDNSFallback`, `TestCLIDiscoveryLiteralSkipsDNS` in
[discovery_dns_test.go](../../../discovery_dns_test.go).

### Requirement: Preserve one request budget and transport identity

DNS, every fallback attempt, connection, TLS, and HTTP reading SHALL share the
request's timeout budget. Cancellation SHALL stop outstanding resolution; an
unresponsive resolver MAY consume the entire budget. Original HTTP Host, TLS
SNI, certificate verification, HTTPS restrictions, and redirect policy SHALL
remain. Fallback SHALL NOT bypass a failed proxy or replace DNS performed by
that proxy; proxy-host resolution SHALL retain system DNS. No system DNS change
or DNS cache SHALL be introduced.

#### Scenario: Resolver consumes the request budget

- **WHEN** one resolver remains unresponsive until the request deadline
- **THEN** later resolvers are not promised an attempt or a fresh timeout
- **AND** the request terminates without an update being confirmed

##### Evidence

Source: [#4](https://github.com/agross/dyndns-updater/issues/4). Acceptance:
`TestCLIFallbackDeadline`, `TestCLIFallbackTLSValidationAndConnectionFailure` in
[fallback_journey_test.go](../../../fallback_journey_test.go),
`TestCLIFallbackSharedDNSAndHTTPDeadline`, `TestCLIFallbackPreservesProxyPolicy`
in [fallback_limits_test.go](../../../fallback_limits_test.go).

### Requirement: Retain normal failure and recovery semantics

Resolver exhaustion SHALL preserve confirmed addresses, independent profile
outcomes, existing retry restrictions, and durable notification semantics. It
SHALL NOT invent a provider cooldown. Later invocations SHALL retry under
existing rules; successful DNS alone SHALL NOT mean provider recovery.

#### Scenario: One provider cannot resolve while another succeeds

- **WHEN** a profile exhausts resolution while an independent profile succeeds
- **THEN** the failed profile retains prior confirmation and the other retains
  its new confirmation
- **AND** the invocation exits nonzero and follows normal failure notification
  rules

##### Evidence

Source: [#4](https://github.com/agross/dyndns-updater/issues/4). Acceptance:
`TestCLIFallbackFailureRecovery` in
[fallback_journey_test.go](../../../fallback_journey_test.go).
