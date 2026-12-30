// Package cli exposes the pgBadger report operations as subcommands of the
// binary, so the same executable can be invoked either as an MCP server (stdio
// JSON-RPC) or as a plain CLI tool composable from a shell or another agent.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/h0rn3t/pgbadger-mcp/internal/pgbadger"
	"github.com/h0rn3t/pgbadger-mcp/internal/tools"
)

// Run dispatches a CLI subcommand. Returns a process exit code.
func Run(args []string, client *pgbadger.Client) int {
	if len(args) == 0 {
		printUsage(os.Stdout)
		return 0
	}
	switch args[0] {
	case "help", "--help", "-h":
		printUsage(os.Stdout)
		return 0
	case "list-reports":
		return cmdListReports(client, args[1:])
	case "summary":
		return runView(client, "summary", args[1:], false, func(r *pgbadger.Report, _ *commonFlags) string {
			return tools.FormatSummary(r)
		})
	case "slowest-queries":
		return runQueryView(client, "slowest-queries", args[1:], "Slowest individual queries", "slowest")
	case "frequent-queries":
		return runQueryView(client, "frequent-queries", args[1:], "Most frequent queries", "frequent")
	case "time-consuming-queries":
		return runQueryView(client, "time-consuming-queries", args[1:], "Time consuming queries", "time-consuming")
	case "normalized-queries":
		return runQueryView(client, "normalized-queries", args[1:], "Normalized slowest queries", "normalized")
	case "search-queries":
		return cmdSearchQueries(client, args[1:])
	case "events":
		return runView(client, "events", args[1:], true, func(r *pgbadger.Report, cf *commonFlags) string {
			return tools.FormatEvents(r, cf.limit, cf.maxq)
		})
	case "connections":
		return runStatsView(client, "connections", args[1:], "Connections", "connections")
	case "sessions":
		return runStatsView(client, "sessions", args[1:], "Sessions", "sessions")
	case "checkpoints":
		return runStatsView(client, "checkpoints", args[1:], "Checkpoints", "checkpoints")
	case "vacuum":
		return runStatsView(client, "vacuum", args[1:], "Autovacuum", "vacuums")
	case "temp-files":
		return runView(client, "temp-files", args[1:], true, func(r *pgbadger.Report, cf *commonFlags) string {
			return tools.FormatTempFiles(r, cf.limit, cf.maxq)
		})
	case "locks":
		return runView(client, "locks", args[1:], true, func(r *pgbadger.Report, cf *commonFlags) string {
			return tools.FormatLocks(r, cf.limit, cf.maxq)
		})
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n\n", args[0])
		printUsage(os.Stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `Usage: pgbadger-mcp <command> [options]

Reports:
  list-reports              List available daily/weekly reports

Query views (--date YYYY-MM-DD | --week N, default latest day):
  summary                   Global stats overview + report metadata
  slowest-queries           Slowest individual queries
  frequent-queries          Most frequent queries
  time-consuming-queries    Most time-consuming queries
  normalized-queries        Normalized slowest queries
  search-queries            Find ranked SQL by fragment and saved sample time

Event & operational views:
  events                    Errors/events + log-level totals
  connections               Connection activity
  sessions                  Session activity
  checkpoints               Checkpoint activity
  temp-files                Temporary-file activity
  locks                     Lock activity
  vacuum                    Autovacuum/autoanalyze activity

Server:
  mcp                       Run as MCP server over stdio (also the default
                            when invoked with no arguments)

Run 'pgbadger-mcp <command> --help' for command-specific options.

Environment:
  PGBADGER_URL              Base URL of the published pgBadger reports (required)
  PGBADGER_TIMEOUT          HTTP timeout (default 30s)
  PGBADGER_BASIC_AUTH       Optional "user:pass" for HTTP Basic auth
  PGBADGER_TIMEZONE         Report time zone for search samples (default UTC)
`)
}

// --- shared command plumbing ---

type commonFlags struct {
	date  string
	week  string
	force bool
	limit int
	maxq  int
}

func addCommon(fs *flag.FlagSet, withLimit bool) *commonFlags {
	cf := &commonFlags{}
	fs.StringVar(&cf.date, "date", "", "Report day as YYYY-MM-DD (default: latest available)")
	fs.StringVar(&cf.week, "week", "", "Report week number, e.g. 24 (instead of a day)")
	fs.BoolVar(&cf.force, "force", false, "Bypass cache and re-fetch the report")
	if withLimit {
		fs.IntVar(&cf.limit, "limit", tools.DefaultLimit, "Maximum number of rows")
		fs.IntVar(&cf.maxq, "max-query-chars", tools.DefaultMaxQueryChars, "Max query/error chars per row")
	}
	return cf
}

func runView(client *pgbadger.Client, name string, args []string, withLimit bool, render func(*pgbadger.Report, *commonFlags) string) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	cf := addCommon(fs, withLimit)
	if code, ok := parseFlagsOnly(fs, args); !ok {
		return code
	}
	r, err := client.Report(context.Background(), cf.date, cf.week, cf.force)
	if err != nil {
		return failf("%v", err)
	}
	fmt.Println(render(r, cf))
	return 0
}

func runQueryView(client *pgbadger.Client, name string, args []string, title, table string) int {
	return runView(client, name, args, true, func(r *pgbadger.Report, cf *commonFlags) string {
		return tools.FormatQueries(title, r, table, cf.limit, cf.maxq)
	})
}

func runStatsView(client *pgbadger.Client, name string, args []string, title, group string) int {
	return runView(client, name, args, false, func(r *pgbadger.Report, _ *commonFlags) string {
		return tools.FormatStats(title, r, group)
	})
}

func cmdSearchQueries(client *pgbadger.Client, args []string) int {
	fs := flag.NewFlagSet("search-queries", flag.ContinueOnError)
	cf := addCommon(fs, true)
	var terms []string
	fs.Func("term", "Required SQL fragment (repeat up to 8 times to match all)", func(s string) error {
		terms = append(terms, s)
		return nil
	})
	phase := fs.String("phase", "", "Limit to query, bind or prepare")
	from := fs.String("from-utc", "", "Inclusive sample start, e.g. 2026-06-09T14:05:00Z")
	to := fs.String("to-utc", "", "Inclusive sample end in UTC")
	zone := fs.String("timezone", "", "Report time zone, e.g. Europe/Paris (default PGBADGER_TIMEZONE or UTC)")
	if code, ok := parseFlagsOnly(fs, args); !ok {
		return code
	}
	q, err := pgbadger.NewQuerySearch(terms, *phase, *from, *to, *zone)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	r, err := client.Report(context.Background(), cf.date, cf.week, cf.force)
	if err != nil {
		return failf("%v", err)
	}
	fmt.Println(tools.FormatQuerySearch(r, q, cf.limit, cf.maxq))
	return 0
}

func cmdListReports(client *pgbadger.Client, args []string) int {
	fs := flag.NewFlagSet("list-reports", flag.ContinueOnError)
	if code, ok := parseFlagsOnly(fs, args); !ok {
		return code
	}
	rl, err := client.ListReports(context.Background())
	if err != nil {
		return failf("%v", err)
	}
	fmt.Println(tools.FormatReports(rl))
	return 0
}

// --- flag helpers (ported from redmine-mcp) ---

func failf(format string, args ...interface{}) int {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	return 1
}

func parseFlagsOnly(fs *flag.FlagSet, args []string) (exitCode int, ok bool) {
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: pgbadger-mcp %s [flags]\n", fs.Name())
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, false
		}
		return 2, false
	}
	if !checkNoExtraArgs(fs.Name(), fs.Args()) {
		return 2, false
	}
	return 0, true
}

// checkNoExtraArgs reports leftover args. A leftover beginning with '-' is
// almost always a flag placed after a positional — Go's flag package stops at
// the first non-flag, so those flags silently never take effect.
func checkNoExtraArgs(cmd string, extra []string) bool {
	if len(extra) == 0 {
		return true
	}
	for _, a := range extra {
		if strings.HasPrefix(a, "-") {
			fmt.Fprintf(os.Stderr, "%s: unexpected argument %q after positional — flags must precede positional args (try 'pgbadger-mcp %s --help')\n", cmd, a, cmd)
			return false
		}
	}
	fmt.Fprintf(os.Stderr, "%s: unexpected extra argument(s): %v\n", cmd, extra)
	return false
}
