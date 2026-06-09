# report-access Specification

## Purpose

Connect to a published pgBadger report host over HTTP, enumerate available reports, select a report by day/week (defaulting to the latest), parse report sections into structured data, and cache fetched reports.

## Requirements

### Requirement: Connect to a published pgBadger report host

The system SHALL read pgBadger reports over HTTP from a base URL supplied via `PGBADGER_URL`, treating that URL as the root of an incremental pgBadger report directory (global index plus per-day and per-week reports). The system SHALL NOT run the `pgbadger` executable or read PostgreSQL log files.

#### Scenario: Base URL configured

- **WHEN** the server or a CLI command starts with `PGBADGER_URL` set to a reachable report root
- **THEN** the system uses it as the base for all report fetches

#### Scenario: Base URL missing

- **WHEN** a query operation runs but `PGBADGER_URL` is not set
- **THEN** the system returns a clear error naming the missing variable and does not attempt a fetch

#### Scenario: Host unreachable or returns an error status

- **WHEN** a fetch fails with a network error or a non-2xx HTTP status
- **THEN** the system returns an explanatory error including the URL and status, and does not crash the server process

### Requirement: Enumerate available reports

The system SHALL list the reports published at the host — the available per-day reports and per-week reports — so a caller can discover what periods can be queried.

#### Scenario: List published reports

- **WHEN** the caller requests the list of reports
- **THEN** the system returns the available days (as `YYYY-MM-DD`) and weeks (as `week-NN` with year), most recent first

#### Scenario: No reports published

- **WHEN** the host exposes no day or week reports
- **THEN** the system returns an explicit "no reports found" result rather than an error

### Requirement: Select a report by period with latest default

The system SHALL let every query operation target a specific report by day (`YYYY-MM-DD`), by week (`week-NN`), or the global index, and SHALL default to the most recent available day when no period is given.

#### Scenario: Explicit day

- **WHEN** the caller specifies a date that has a published report
- **THEN** the system fetches and reads that day's report

#### Scenario: Explicit week

- **WHEN** the caller specifies a week that has a published report
- **THEN** the system fetches and reads that week's report

#### Scenario: Default to latest

- **WHEN** the caller specifies no period
- **THEN** the system resolves and reads the most recent available day's report

#### Scenario: Requested period not published

- **WHEN** the caller specifies a date or week with no published report
- **THEN** the system returns an error naming the requested period and, when possible, the nearest available periods

### Requirement: Parse report sections into structured data

The system SHALL parse pgBadger's server-rendered HTML report into structured values for the sections it surfaces (report metadata, global statistics, query lists, events, and operational sections), tolerating sections that pgBadger omitted for a given report.

#### Scenario: Parse a complete report

- **WHEN** a fetched report contains a section the system surfaces
- **THEN** the system exposes that section's data through the corresponding query/event operation

#### Scenario: Section absent from report

- **WHEN** a fetched report does not contain a requested section
- **THEN** the operation returns an explicit "not present in this report" result rather than an error

### Requirement: Cache fetched reports

The system SHALL cache each fetched-and-parsed report in process, keyed by its resolved report URL, so repeated queries against the same period reuse the parsed result instead of re-fetching.

#### Scenario: Cache hit on repeated query

- **WHEN** a second query references a period already fetched in the same process
- **THEN** the system serves the cached parsed report without re-fetching

#### Scenario: Forced refresh

- **WHEN** the caller requests a forced refresh
- **THEN** the system re-fetches and re-parses the report, replacing the cache entry
