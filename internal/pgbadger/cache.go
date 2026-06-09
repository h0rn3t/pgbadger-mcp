package pgbadger

import "context"

// Get fetches and parses the report for a period, caching the parsed result in
// process keyed by its resolved URL. A force refresh bypasses and replaces the
// cache entry.
func (c *Client) Get(ctx context.Context, p Period, force bool) (*Report, error) {
	if err := c.requireBase(); err != nil {
		return nil, err
	}
	url := c.baseURL + "/" + p.Path()

	if !force {
		c.mu.Lock()
		rep, ok := c.cache[url]
		c.mu.Unlock()
		if ok {
			return rep, nil
		}
	}

	htmlStr, err := c.fetchString(ctx, p.Path())
	if err != nil {
		return nil, err
	}
	rep, err := ParseReport(htmlStr, p, url)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.cache[url] = rep
	c.mu.Unlock()
	return rep, nil
}

// Report resolves an optional date/week selector to a period (defaulting to the
// latest available day) and returns its parsed report.
func (c *Client) Report(ctx context.Context, date, week string, force bool) (*Report, error) {
	p, err := c.Resolve(ctx, date, week)
	if err != nil {
		return nil, err
	}
	return c.Get(ctx, p, force)
}
