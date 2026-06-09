# event-insights Specification

## Purpose

Surface operational and event-oriented insights from a selected pgBadger report: error/warning events with log-level breakdowns, connection and session statistics, and checkpoint, temp-file, lock, and autovacuum activity.

## Requirements

### Requirement: Error and warning events

The system SHALL expose the report's "Most frequent errors/events" section together with the log-level breakdown, returning event groups with their severity/level, occurrence count, and a representative sample message, ordered by frequency.

#### Scenario: List most frequent errors

- **WHEN** the caller requests events for a selected report with an optional limit N
- **THEN** the system returns up to N event groups ordered by descending occurrence count, each with its level, count, and a sample message

#### Scenario: Log-level totals included

- **WHEN** events are requested
- **THEN** the system also returns the per-level totals (e.g. LOG, WARNING, ERROR, FATAL) when present

#### Scenario: No events recorded

- **WHEN** the report contains no error/warning/fatal events
- **THEN** the system returns an explicit "no events found" result rather than an error

### Requirement: Connection and session statistics

The system SHALL expose connection and session activity from the report, including total connections, peak concurrent connections, and session count/duration, with the per-database / per-user / per-host breakdowns pgBadger provides when present.

#### Scenario: Report connection activity

- **WHEN** the caller requests connection statistics for a selected report
- **THEN** the system returns total connections, the peak concurrent connection figure, and the available per-database/user/host breakdowns

#### Scenario: Report session activity

- **WHEN** the caller requests session statistics for a selected report
- **THEN** the system returns total sessions, total/average session duration, and the available breakdowns when present

### Requirement: Checkpoint, temp-file, lock, and autovacuum activity

The system SHALL expose the operational sections pgBadger reports — checkpoints, temporary files, lock waits, and autovacuum/autoanalyze — each as its own query so callers can request a specific concern.

#### Scenario: Report checkpoint activity

- **WHEN** the caller requests checkpoint statistics
- **THEN** the system returns the checkpoint counts and timing/buffer figures available in the report

#### Scenario: Report temporary file activity

- **WHEN** the caller requests temporary-file statistics
- **THEN** the system returns the number and size of temp files and the queries that generated the largest ones, when present

#### Scenario: Report lock waits

- **WHEN** the caller requests lock statistics
- **THEN** the system returns the most significant lock waits by type and the queries that waited most, when present

#### Scenario: Report autovacuum activity

- **WHEN** the caller requests autovacuum statistics
- **THEN** the system returns autovacuum/autoanalyze counts and the most-affected tables, when present

#### Scenario: Requested section absent from report

- **WHEN** the caller requests an operational section that this report does not contain (e.g. no temp files were logged)
- **THEN** the system returns an explicit "not present in this report" result rather than an error
