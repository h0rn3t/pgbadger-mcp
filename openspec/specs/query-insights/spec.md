# query-insights Specification

## Purpose

Surface query-oriented insights from a selected pgBadger report: a global summary plus the slowest individual, most frequent, time-consuming, and normalized slowest queries, with sensible result limits and truncation.

## Requirements

### Requirement: Global summary of a report

The system SHALL expose a summary view of a selected report containing the headline statistics pgBadger reports in its Global Stats / overview: the log time span, number of unique normalized queries, total number of queries, total query duration, query peak, and counts of events and normalized events.

#### Scenario: Summarize the selected report

- **WHEN** the caller requests the summary, optionally for a given period
- **THEN** the system returns a compact, human-readable overview of the headline statistics for that report (defaulting to the latest day)

#### Scenario: Report metadata included

- **WHEN** the summary is produced
- **THEN** it includes report metadata available in the report (e.g. generation time, source log files, parsed-entry count, and the log start/end timestamps) when present

### Requirement: Slowest individual queries

The system SHALL return the queries with the highest individual execution time from the report's "Slowest individual queries" section, each with its duration and (truncated) query text.

#### Scenario: List slowest queries

- **WHEN** the caller requests the slowest queries with an optional limit N
- **THEN** the system returns up to N entries ordered by descending individual duration

### Requirement: Most frequent queries

The system SHALL return the normalized queries that occur most often from the report's "Most frequent queries" section, each with its occurrence count, total/average duration, and (truncated) normalized query text.

#### Scenario: List most frequent queries

- **WHEN** the caller requests the most frequent queries with an optional limit N
- **THEN** the system returns up to N normalized queries ordered by descending occurrence count

### Requirement: Time-consuming queries

The system SHALL return the normalized queries that consume the most cumulative execution time from the report's "Time Consuming queries" section, each with total duration, occurrence count, average duration, and (truncated) normalized query text.

#### Scenario: List time-consuming queries

- **WHEN** the caller requests the time-consuming queries with an optional limit N
- **THEN** the system returns up to N normalized queries ordered by descending total duration

### Requirement: Normalized slowest queries

The system SHALL return the report's "Normalized slowest queries" section — normalized queries ranked by average duration — each with average/min/max duration, occurrence count, and (truncated) normalized query text.

#### Scenario: List normalized slowest queries

- **WHEN** the caller requests the normalized slowest queries with an optional limit N
- **THEN** the system returns up to N normalized queries ordered by descending average duration

### Requirement: Query result limits and truncation

The system SHALL apply a default result limit when none is supplied and SHALL truncate long query text to a bounded length to keep responses compact, while indicating that truncation occurred.

#### Scenario: Default limit applied

- **WHEN** the caller requests a query view without specifying a limit
- **THEN** the system returns a sensible default number of entries (e.g. 20)

#### Scenario: Long query text truncated

- **WHEN** a returned query's text exceeds the configured maximum length
- **THEN** the system truncates it and marks it as truncated
