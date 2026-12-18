package ticker

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"time"

	"github.com/wnjoon/go-yfinance/internal/endpoints"
	"github.com/wnjoon/go-yfinance/pkg/client"
	"github.com/wnjoon/go-yfinance/pkg/models"
)

// optionsCache stores expiration dates after the first fetch. A cache value is
// immutable once published: refreshes build a new value and swap the pointer
// under Ticker.mu, so readers never observe a partially updated map.
type optionsCache struct {
	expirations map[string]int64 // UTC date string (YYYY-MM-DD) -> unix timestamp
	strikes     []float64
}

// newOptionsCache builds an optionsCache from a response's expiration dates. Expiration
// keys are UTC dates, matching how Yahoo encodes them (midnight UTC).
func newOptionsCache(expirationDates []int64, strikes []float64) *optionsCache {
	c := &optionsCache{
		expirations: make(map[string]int64, len(expirationDates)),
		strikes:     strikes,
	}
	for _, ts := range expirationDates {
		c.expirations[time.Unix(ts, 0).UTC().Format("2006-01-02")] = ts
	}
	return c
}

// sortedTimes returns the cached expirations as UTC times, ascending.
func (c *optionsCache) sortedTimes() []time.Time {
	stamps := make([]int64, 0, len(c.expirations))
	for _, ts := range c.expirations {
		stamps = append(stamps, ts)
	}
	sort.Slice(stamps, func(i, j int) bool { return stamps[i] < stamps[j] })
	times := make([]time.Time, len(stamps))
	for i, ts := range stamps {
		times[i] = time.Unix(ts, 0).UTC()
	}
	return times
}

// sortedDates returns the cached expiration date keys, ascending.
func (c *optionsCache) sortedDates() []string {
	dates := make([]string, 0, len(c.expirations))
	for k := range c.expirations {
		dates = append(dates, k)
	}
	sort.Strings(dates)
	return dates
}

func (t *Ticker) loadOptionsCache() *optionsCache {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.optionsCache
}

// Options returns all available expiration dates for options, sorted ascending.
// Times are midnight UTC, so Format("2006-01-02") gives the same date as Yahoo
// regardless of the machine's local time zone.
func (t *Ticker) Options() ([]time.Time, error) {
	if c := t.loadOptionsCache(); c != nil && len(c.expirations) > 0 {
		return c.sortedTimes(), nil
	}

	c, err := t.refreshExpirations()
	if err != nil {
		return nil, err
	}
	return c.sortedTimes(), nil
}

// refreshExpirations fetches the expirations and replaces the cache wholesale.
func (t *Ticker) refreshExpirations() (*optionsCache, error) {
	resp, err := t.fetchOptions("")
	if err != nil {
		return nil, err
	}
	return t.storeExpirations(resp)
}

// OptionChain returns the option chain for a specific expiration date
// (YYYY-MM-DD, UTC). If date is empty, returns the nearest expiration.
//
// If date is not among the cached expirations and the cache existed before this
// call (it may be stale), the expirations are re-fetched exactly once. If the
// expirations were fetched during this call, they are not fetched again. When
// the date is still missing an error listing the available dates (ascending) is
// returned.
func (t *Ticker) OptionChain(date string) (*models.OptionChain, error) {
	// If no date specified, fetch default (nearest expiration)
	if date == "" {
		resp, err := t.fetchOptions("")
		if err != nil {
			return nil, err
		}
		return t.parseOptionChain(resp)
	}

	// Ensure we have expiration dates cached
	c := t.loadOptionsCache()
	existed := c != nil && len(c.expirations) > 0
	if !existed {
		var err error
		if c, err = t.refreshExpirations(); err != nil {
			return nil, err
		}
	}

	timestamp, ok := c.expirations[date]
	if !ok && existed {
		// The cache predates this call and may be stale: refetch once.
		var err error
		if c, err = t.refreshExpirations(); err != nil {
			return nil, err
		}
		timestamp, ok = c.expirations[date]
	}
	if !ok {
		return nil, fmt.Errorf("expiration date %s not found, available: %v", date, c.sortedDates())
	}

	resp, err := t.fetchOptions(fmt.Sprintf("%d", timestamp))
	if err != nil {
		return nil, err
	}

	return t.parseOptionChain(resp)
}

// OptionChainAtExpiry is an alias for OptionChain with a specific date.
func (t *Ticker) OptionChainAtExpiry(date time.Time) (*models.OptionChain, error) {
	return t.OptionChain(date.Format("2006-01-02"))
}

// fetchOptions fetches options data from Yahoo Finance API.
func (t *Ticker) fetchOptions(dateParam string) (*models.OptionChainResponse, error) {
	if t.optionsFetcher != nil {
		return t.optionsFetcher(dateParam)
	}
	apiURL := fmt.Sprintf("%s/%s", endpoints.OptionsURL, t.symbol)

	params := url.Values{}
	if dateParam != "" {
		params.Set("date", dateParam)
	}

	rawResp, err := t.auth.GetWithCrumb(apiURL, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch options: %w", err)
	}
	if rawResp.StatusCode >= 400 {
		return nil, client.HTTPStatusToError(rawResp.StatusCode, rawResp.Body)
	}

	var resp models.OptionChainResponse
	if err := json.Unmarshal([]byte(rawResp.Body), &resp); err != nil {
		return nil, fmt.Errorf("failed to fetch options: %w", err)
	}

	if resp.OptionChain.Error != nil {
		return nil, fmt.Errorf("API error: %s - %s",
			resp.OptionChain.Error.Code,
			resp.OptionChain.Error.Description)
	}

	if len(resp.OptionChain.Result) == 0 {
		return nil, fmt.Errorf("no options data available for %s", t.symbol)
	}

	return &resp, nil
}

// storeExpirations replaces the options cache with one built from resp.
func (t *Ticker) storeExpirations(resp *models.OptionChainResponse) (*optionsCache, error) {
	if len(resp.OptionChain.Result) == 0 {
		return nil, fmt.Errorf("no options data in response")
	}

	c := newOptionsCache(resp.OptionChain.Result[0].ExpirationDates, resp.OptionChain.Result[0].Strikes)

	t.mu.Lock()
	t.optionsCache = c
	t.mu.Unlock()

	return c, nil
}

// parseOptionChain parses the option chain from the API response.
func (t *Ticker) parseOptionChain(resp *models.OptionChainResponse) (*models.OptionChain, error) {
	if len(resp.OptionChain.Result) == 0 {
		return nil, fmt.Errorf("no options data in response")
	}

	result := resp.OptionChain.Result[0]

	// Cache expirations if not already cached
	t.mu.Lock()
	if t.optionsCache == nil {
		t.optionsCache = newOptionsCache(result.ExpirationDates, result.Strikes)
	}
	t.mu.Unlock()

	if len(result.Options) == 0 {
		return &models.OptionChain{
			Calls:      []models.Option{},
			Puts:       []models.Option{},
			Underlying: &result.Quote,
		}, nil
	}

	opt := result.Options[0]

	return &models.OptionChain{
		Calls:      opt.Calls,
		Puts:       opt.Puts,
		Underlying: &result.Quote,
		Expiration: time.Unix(opt.ExpirationDate, 0).UTC(),
	}, nil
}

// Strikes returns available strike prices for options.
func (t *Ticker) Strikes() ([]float64, error) {
	if c := t.loadOptionsCache(); c != nil && len(c.strikes) > 0 {
		return c.strikes, nil
	}

	// Fetch options to populate cache
	if _, err := t.Options(); err != nil {
		return nil, err
	}

	c := t.loadOptionsCache()
	if c == nil {
		return nil, fmt.Errorf("no strikes data available")
	}

	return c.strikes, nil
}

// OptionsJSON returns raw JSON response for debugging.
func (t *Ticker) OptionsJSON() ([]byte, error) {
	resp, err := t.fetchOptions("")
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(resp, "", "  ")
}
