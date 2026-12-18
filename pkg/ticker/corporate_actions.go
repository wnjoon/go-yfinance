package ticker

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/wnjoon/go-yfinance/pkg/models"
)

const millisPerDay = int64(24 * 60 * 60 * 1000)

// CorporateActions returns the dividends, splits and other corporate events
// from the quoteSummary "corporateActions" module.
//
// Event dates are sent by Yahoo as midnight in the exchange timezone and are
// rounded to the nearest UTC day (matching Python yfinance), so the returned
// Date is always midnight UTC of the calendar date. An empty list yields an
// empty, non-nil slice. A payload without the corporateActions list, or with a
// row lacking meta.dateEpochMs, is an error. The result is cached per Ticker
// until ClearCache is called; the returned slice is a copy.
//
// Example:
//
//	actions, err := ticker.CorporateActions()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, a := range actions {
//	    if a.Amount != nil {
//	        fmt.Printf("%s %s %.4f\n", a.Date.Format("2006-01-02"), a.Type, *a.Amount)
//	    } else {
//	        fmt.Printf("%s %s %s\n", a.Date.Format("2006-01-02"), a.Type, a.Ratio)
//	    }
//	}
func (t *Ticker) CorporateActions() ([]models.CorporateAction, error) {
	t.mu.RLock()
	cached, gen := t.corporateActionsCache, t.cacheGeneration
	t.mu.RUnlock()
	if cached != nil {
		return cloneCorporateActions(cached), nil
	}

	data, err := t.fetchQuoteSummary([]string{"corporateActions"})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch corporate actions: %w", err)
	}
	actions, err := parseCorporateActions(data)
	if err != nil {
		return nil, err
	}

	t.mu.Lock()
	if t.cacheGeneration == gen {
		t.corporateActionsCache = actions
	}
	t.mu.Unlock()

	return cloneCorporateActions(actions), nil
}

func parseCorporateActions(data map[string]interface{}) ([]models.CorporateAction, error) {
	module, ok := data["corporateActions"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("failed to parse corporate actions: corporateActions module not found")
	}
	list, ok := module["corporateActions"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("failed to parse corporate actions: corporateActions list not found")
	}

	actions := make([]models.CorporateAction, 0, len(list))
	for i, item := range list {
		row, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("failed to parse corporate actions: row %d is not an object", i)
		}
		meta, ok := row["meta"].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("failed to parse corporate actions: row %d has no meta", i)
		}
		ms, ok := epochMillis(meta["dateEpochMs"])
		if !ok {
			return nil, fmt.Errorf("failed to parse corporate actions: row %d has no valid dateEpochMs", i)
		}
		eventType, _ := meta["eventType"].(string)
		ratio, _ := meta["splitRatio"].(string)
		message, _ := row["message"].(string)
		actions = append(actions, models.CorporateAction{
			Date:        roundToUTCDay(ms),
			Type:        eventType,
			Amount:      lenientFloat(meta["amount"]),
			Ratio:       ratio,
			Description: message,
		})
	}
	return actions, nil
}

// epochMillis reads a millisecond epoch given as a number or numeric string.
func epochMillis(v interface{}) (int64, bool) {
	f := lenientFloat(v)
	if f == nil || math.Abs(*f) > 1e17 {
		return 0, false
	}
	return int64(*f), true
}

// lenientFloat parses a JSON number or numeric string; anything else
// (including NaN/Inf) yields nil.
func lenientFloat(v interface{}) *float64 {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return nil
		}
		f = parsed
	default:
		return nil
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return &f
}

// roundToUTCDay rounds a millisecond epoch to the nearest UTC midnight, with
// exact half-day ties going to the even day, like pandas Timestamp.round("D").
func roundToUTCDay(ms int64) time.Time {
	days := ms / millisPerDay
	rem := ms % millisPerDay
	if rem < 0 {
		days--
		rem += millisPerDay
	}
	if rem*2 > millisPerDay || (rem*2 == millisPerDay && days%2 != 0) {
		days++
	}
	return time.Unix(days*86400, 0).UTC()
}

func cloneCorporateActions(in []models.CorporateAction) []models.CorporateAction {
	out := make([]models.CorporateAction, len(in))
	for i, a := range in {
		a.Amount = cloneCorporateActionFloat(a.Amount)
		out[i] = a
	}
	return out
}

func cloneCorporateActionFloat(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
