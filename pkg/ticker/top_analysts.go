package ticker

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/wnjoon/go-yfinance/internal/endpoints"
	"github.com/wnjoon/go-yfinance/pkg/client"
	"github.com/wnjoon/go-yfinance/pkg/models"
)

// topAnalystsPageSize is the page size requested from Yahoo, which caps the
// ratings endpoint at 100 items per request.
const topAnalystsPageSize = 100

// ratingsRaw is a Yahoo {"raw": n, "fmt": "..."} score wrapper.
type ratingsRaw struct {
	Raw *float64 `json:"raw"`
}

func (r *ratingsRaw) value() *float64 {
	if r == nil {
		return nil
	}
	return r.Raw
}

type ratingsItem struct {
	Analyst          string      `json:"analyst"`
	FinScore         *ratingsRaw `json:"fin_score"`
	Dir              *ratingsRaw `json:"dir"`
	PT               *ratingsRaw `json:"pt"`
	RatingCurrent    string      `json:"rating_current"`
	PTCurrent        *float64    `json:"pt_current"`
	AnnouncementDate string      `json:"announcement_date"`
}

type ratingsResponse struct {
	Items []ratingsItem `json:"items"`
	Total int           `json:"total"`
}

// TopAnalysts returns the "Top Analysts" table from Yahoo's analyst-insights
// page: one row per firm with its current rating, price target and Yahoo's
// accuracy scores for that firm on this ticker. Rows keep Yahoo's order, best
// overall score first, and only current ratings are included.
//
// Yahoo serves at most 100 rows per request, so the method pages by offset
// until Yahoo returns an empty page or the reported total is reached. The
// result is never nil: tickers without analyst coverage (indices, for example)
// yield an empty slice. Results are cached per Ticker until ClearCache is
// called; errors are not cached.
//
// This matches Python yfinance's Ticker.top_analysts property. The request is
// crumb-authenticated, as every Python yfinance request is.
//
// Example:
//
//	t, _ := ticker.New("AMZN")
//	defer t.Close()
//
//	analysts, err := t.TopAnalysts()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, a := range analysts {
//	    if a.PriceTarget != nil {
//	        fmt.Printf("%s: %s, target %.2f\n", a.Firm, a.Rating, *a.PriceTarget)
//	    }
//	}
func (t *Ticker) TopAnalysts() ([]models.TopAnalyst, error) {
	var cached []models.TopAnalyst
	gen := t.readAnalysisCache(func(c *analysisCache) { cached = c.topAnalysts })
	if cached != nil {
		return cloneTopAnalysts(cached), nil
	}

	result, err := t.fetchTopAnalysts()
	if err != nil {
		return nil, err
	}

	t.writeAnalysisCache(gen, func(c *analysisCache) { c.topAnalysts = result })
	return cloneTopAnalysts(result), nil
}

func (t *Ticker) fetchTopAnalysts() ([]models.TopAnalyst, error) {
	get := t.auth.GetWithCrumb
	if t.ratingsGetter != nil {
		get = t.ratingsGetter
	}

	result := []models.TopAnalyst{}
	count := 0
	for {
		params := url.Values{}
		params.Set("symbol", t.symbol)
		params.Set("limit", strconv.Itoa(topAnalystsPageSize))
		params.Set("offset", strconv.Itoa(count))
		params.Set("order_by", "fin_score")
		params.Set("desc", "true")
		params.Set("exclude_noncurrent", "true")

		resp, err := get(endpoints.RatingsURL, params)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch top analysts: %w", err)
		}
		if resp.StatusCode == 429 {
			return nil, client.WrapRateLimitError()
		}
		if resp.StatusCode >= 400 {
			return nil, client.HTTPStatusToError(resp.StatusCode, resp.Body)
		}

		var page ratingsResponse
		if err := json.Unmarshal([]byte(resp.Body), &page); err != nil {
			return nil, fmt.Errorf("failed to parse top analysts response: %w", err)
		}

		for _, item := range page.Items {
			result = append(result, models.TopAnalyst{
				Firm:           item.Analyst,
				OverallScore:   item.FinScore.value(),
				DirectionScore: item.Dir.value(),
				PriceScore:     item.PT.value(),
				Rating:         item.RatingCurrent,
				PriceTarget:    item.PTCurrent,
				Date:           parseRatingDate(item.AnnouncementDate),
			})
		}
		count += len(page.Items)

		if len(page.Items) == 0 || count >= page.Total {
			return result, nil
		}
	}
}

// parseRatingDate parses Yahoo's announcement_date ("2026-11-18", or a full
// RFC 3339 timestamp) as UTC. It returns the zero time when unparsable.
func parseRatingDate(s string) time.Time {
	if d, err := time.Parse("2006-01-02", s); err == nil {
		return d
	}
	if d, err := time.Parse(time.RFC3339, s); err == nil {
		return d.UTC()
	}
	return time.Time{}
}

// cloneTopAnalysts deep-copies rows so callers cannot mutate the cache.
func cloneTopAnalysts(in []models.TopAnalyst) []models.TopAnalyst {
	out := make([]models.TopAnalyst, len(in))
	for i, a := range in {
		a.OverallScore = cloneFloat(a.OverallScore)
		a.DirectionScore = cloneFloat(a.DirectionScore)
		a.PriceScore = cloneFloat(a.PriceScore)
		a.PriceTarget = cloneFloat(a.PriceTarget)
		out[i] = a
	}
	return out
}

func cloneFloat(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
