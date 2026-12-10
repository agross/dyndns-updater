# Configuration

## Purpose

Define the one-shot CLI's validated configuration and exact profile naming
rules. This is a retrospective baseline; see [provenance](../../README.md).

## Requirements

### Requirement: Validate configuration before side effects

The CLI SHALL load exactly one YAML document, limited to 1 MiB, from `--config`
or `/etc/dyndns-updater.yaml`. It SHALL reject unknown or duplicate keys,
invalid durations, unsupported providers, invalid credentials or targets, and
invalid source entries across all profiles before discovery, provider requests,
mail, state locking, or state writes. `state` and `sendmail` SHALL be absolute
paths; the recipient SHALL be nonempty and reject header/argument injection.

#### Scenario: An invalid later profile cannot cause partial work

- **GIVEN** an otherwise usable first profile and invalid configuration later in
  the document
- **WHEN** the CLI loads that configuration
- **THEN** it exits nonzero without network or mail activity or state/lock
  creation
- **AND** an existing state file remains byte-identical

##### Evidence

Sources: [#2](https://github.com/agross/dyndns-updater/issues/2),
[#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestConfigurationValidationAtCLI`, `TestInvalidConfigDoesNotLeakOrMail` in
[config_test.go](../../../config_test.go) and
[journeys_test.go](../../../journeys_test.go).

### Requirement: Provide bounded operation defaults

The CLI SHALL default `refresh` to `600h`, `timeout` to `30s`, `state` to
`/var/lib/dyndns-updater/state.json`, `sendmail` to `/usr/sbin/sendmail`, and
`recipient` to `root`. Configured refresh and timeout SHALL be positive Go
durations. The CLI SHALL perform one invocation's work and exit; it SHALL NOT
require a daemon.

#### Scenario: Default refresh reaches its boundary

- **GIVEN** successful confirmation and no configured refresh override
- **WHEN** the same address is detected before 600 hours have elapsed
- **THEN** no provider request is made
- **WHEN** the next invocation reaches 600 hours since confirmation
- **THEN** an update is due, subject to provider retry restrictions

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2). Acceptance:
`TestUpdateJourney` in [update_test.go](../../../update_test.go),
`TestConfigurationValidationAtCLI` in [config_test.go](../../../config_test.go).

### Requirement: Name profiles with exact YAML mapping keys

`profiles` SHALL be a nonempty YAML mapping keyed by nonempty strings. A
separate `name` field, legacy list syntax, non-string keys, duplicate decoded
names, Unicode controls, format controls, and line/paragraph separators SHALL be
rejected. Names SHALL retain exact decoded case, whitespace, and Unicode without
normalization. Profiles SHALL be processed in ascending decoded-name order, also
used for new summaries.

#### Scenario: Quoting changes syntax, not identity

- **GIVEN** a profile named `Home DNS` with persisted state
- **WHEN** its YAML key changes from unquoted to quoted `Home DNS`
- **THEN** it uses the same profile-name state lookup
- **AND** `home DNS` and ` Home DNS` remain distinct names

#### Scenario: Duplicate decoded names are rejected

- **WHEN** a mapping contains both `Home DNS` and a quoted key decoding to
  `Home DNS`
- **THEN** the CLI rejects the configuration before side effects

##### Evidence

Source: [#17](https://github.com/agross/dyndns-updater/issues/17). Acceptance:
`TestCLIMappingNames`, `TestCLIRejectUnsafeMappingNames`,
`TestCLISafeNameRenderingAndOrder` in [names_test.go](../../../names_test.go),
`TestCLIExactDecodedNameIdentity` in
[names_journey_test.go](../../../names_journey_test.go).

### Requirement: Require explicit ordered source objects

Each profile SHALL have a nonempty `sources` sequence. Each entry SHALL contain
exactly one nonempty string selector/value pair: `if`, `web`, or `url`. Unknown
properties, duplicate keys, scalar entries, multiple selectors, and unknown
named services SHALL fail validation. Legacy `interface` and scalar/prefix
source syntax SHALL be rejected without an alias or automatic migration.

#### Scenario: Unreached invalid source still fails validation

- **GIVEN** a valid preferred source followed by an invalid source object
- **WHEN** the CLI loads the configuration
- **THEN** it rejects the document without trying the preferred source

##### Evidence

Source: [#3](https://github.com/agross/dyndns-updater/issues/3). Acceptance:
`TestCLIRejectSourceConfigurations` in
[discovery_validation_test.go](../../../discovery_validation_test.go),
`TestCLIDiscoverySourceObjects` in
[discovery_objects_test.go](../../../discovery_objects_test.go).

### Requirement: Restrict provider endpoint overrides

Provider endpoints SHALL default to their documented URLs and MAY be overridden
for a trusted proxy or tests. Overrides SHALL require HTTPS, except HTTP to a
literal loopback IP, and SHALL reject embedded credentials, query strings, and
fragments. Discovery URL validation SHALL follow the address-discovery
capability.

#### Scenario: Insecure remote endpoint is rejected

- **WHEN** a profile configures an HTTP endpoint on a non-loopback host
- **THEN** validation fails before credentials can be sent

##### Evidence

Source: [#2](https://github.com/agross/dyndns-updater/issues/2). Acceptance:
`TestInvalidConfigDoesNotLeakOrMail` in
[journeys_test.go](../../../journeys_test.go).
