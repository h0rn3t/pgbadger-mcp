package pgbadger

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Period identifies a single published report: a day, a week, or the global index.
type Period struct {
	Kind  string // "day", "week", or "global"
	Year  int
	Month int
	Day   int
	Week  int

	path string // resolved relative path to the report's index.html
}

// Path returns the report path relative to the base URL.
func (p Period) Path() string { return p.path }

// String returns a human label for the period.
func (p Period) String() string {
	switch p.Kind {
	case "day":
		return fmt.Sprintf("%04d-%02d-%02d", p.Year, p.Month, p.Day)
	case "week":
		return fmt.Sprintf("%04d week-%02d", p.Year, p.Week)
	default:
		return "global"
	}
}

func globalPeriod() Period {
	return Period{Kind: "global", path: "index.html"}
}

func dayPeriod(y, m, d int) Period {
	return Period{Kind: "day", Year: y, Month: m, Day: d,
		path: fmt.Sprintf("%04d/%02d/%02d/index.html", y, m, d)}
}

func weekPeriod(y, num int, dir string) Period {
	return Period{Kind: "week", Year: y, Week: num,
		path: fmt.Sprintf("%04d/%s/index.html", y, dir)}
}

// DayRef is an available daily report.
type DayRef struct{ Year, Month, Day int }

// Date renders the day as YYYY-MM-DD.
func (d DayRef) Date() string { return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day) }

func (d DayRef) less(o DayRef) bool {
	if d.Year != o.Year {
		return d.Year < o.Year
	}
	if d.Month != o.Month {
		return d.Month < o.Month
	}
	return d.Day < o.Day
}

// WeekRef is an available weekly report.
type WeekRef struct {
	Year, Num int
	Dir       string // exact directory name, e.g. "week-24"
}

// ReportList is the set of reports published at the host.
type ReportList struct {
	Days  []DayRef
	Weeks []WeekRef
}

var (
	hrefRe  = regexp.MustCompile(`href="([^"?][^"]*)"`)
	monthRe = regexp.MustCompile(`^(\d{2})/$`)
	dayRe   = regexp.MustCompile(`^(\d{2})/$`)
	weekRe  = regexp.MustCompile(`^week-(\d+)/$`)
)

// dirEntries extracts the relative subdirectory hrefs from an Apache-style
// autoindex listing (entries ending in "/", excluding absolute and sort links).
func dirEntries(body string) []string {
	var out []string
	for _, m := range hrefRe.FindAllStringSubmatch(body, -1) {
		h := m[1]
		if h == "" || strings.HasPrefix(h, "/") || strings.HasPrefix(h, "http") {
			continue
		}
		out = append(out, h)
	}
	return out
}

// candidateYears returns the years to probe for reports: the current year and
// the three preceding it (newest first).
func (c *Client) candidateYears() []int {
	y := c.now().Year()
	return []int{y, y - 1, y - 2, y - 3}
}

// ListReports enumerates the available daily and weekly reports by walking the
// host's directory listings. Results are sorted most-recent-first. If the host
// has autoindex disabled the listings come back empty and the result is empty.
func (c *Client) ListReports(ctx context.Context) (*ReportList, error) {
	if err := c.requireBase(); err != nil {
		return nil, err
	}
	rl := &ReportList{}
	for _, year := range c.candidateYears() {
		body, err := c.fetchString(ctx, fmt.Sprintf("%04d/", year))
		if err != nil {
			continue // year dir absent (404) or unreachable — skip
		}
		for _, e := range dirEntries(body) {
			if m := weekRe.FindStringSubmatch(e); m != nil {
				num, _ := atoi(m[1])
				rl.Weeks = append(rl.Weeks, WeekRef{Year: year, Num: num, Dir: strings.TrimSuffix(e, "/")})
				continue
			}
			if m := monthRe.FindStringSubmatch(e); m != nil {
				month, _ := atoi(m[1])
				mbody, err := c.fetchString(ctx, fmt.Sprintf("%04d/%02d/", year, month))
				if err != nil {
					continue
				}
				for _, de := range dirEntries(mbody) {
					if dm := dayRe.FindStringSubmatch(de); dm != nil {
						day, _ := atoi(dm[1])
						rl.Days = append(rl.Days, DayRef{Year: year, Month: month, Day: day})
					}
				}
			}
		}
	}
	sort.Slice(rl.Days, func(i, j int) bool { return rl.Days[j].less(rl.Days[i]) })
	sort.Slice(rl.Weeks, func(i, j int) bool {
		if rl.Weeks[i].Year != rl.Weeks[j].Year {
			return rl.Weeks[i].Year > rl.Weeks[j].Year
		}
		return rl.Weeks[i].Num > rl.Weeks[j].Num
	})
	return rl, nil
}

// LatestDay resolves the most recent available daily report.
func (c *Client) LatestDay(ctx context.Context) (Period, error) {
	rl, err := c.ListReports(ctx)
	if err != nil {
		return Period{}, err
	}
	if len(rl.Days) == 0 {
		return Period{}, fmt.Errorf("no daily reports found at %s (is the host reachable and directory listing enabled?)", c.baseURL)
	}
	d := rl.Days[0]
	return dayPeriod(d.Year, d.Month, d.Day), nil
}

var dateRe = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)

// Resolve maps optional date/week selectors to a Period, defaulting to the
// latest available day when neither is given.
func (c *Client) Resolve(ctx context.Context, date, week string) (Period, error) {
	date, week = strings.TrimSpace(date), strings.TrimSpace(week)
	switch {
	case date != "":
		m := dateRe.FindStringSubmatch(date)
		if m == nil {
			return Period{}, fmt.Errorf("invalid date %q (want YYYY-MM-DD)", date)
		}
		y, _ := atoi(m[1])
		mo, _ := atoi(m[2])
		d, _ := atoi(m[3])
		return dayPeriod(y, mo, d), nil
	case week != "":
		num, ok := atoi(strings.TrimPrefix(week, "week-"))
		if !ok {
			return Period{}, fmt.Errorf("invalid week %q (want a number or week-NN)", week)
		}
		rl, err := c.ListReports(ctx)
		if err != nil {
			return Period{}, err
		}
		for _, w := range rl.Weeks {
			if w.Num == num {
				return weekPeriod(w.Year, w.Num, w.Dir), nil
			}
		}
		var avail []string
		for _, w := range rl.Weeks {
			avail = append(avail, fmt.Sprintf("week-%02d", w.Num))
		}
		return Period{}, fmt.Errorf("week-%02d not published; available: %s", num, strings.Join(avail, ", "))
	default:
		return c.LatestDay(ctx)
	}
}

// Global returns the period for the aggregated global index report.
func (c *Client) Global() Period { return globalPeriod() }
