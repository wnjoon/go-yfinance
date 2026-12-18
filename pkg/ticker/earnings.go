package ticker

import (
	"fmt"
	"strconv"

	"github.com/wnjoon/go-yfinance/pkg/models"
)

// Earnings returns yearly and quarterly revenue and earnings history from
// the quoteSummary "earnings" module, plus the financial currency
// (default "USD").
//
// A missing module or an empty chart yields an empty result (non-nil slices)
// rather than an error. HTTP and parse failures are returned as errors, like
// the other quoteSummary based methods. The result is cached per Ticker until
// ClearCache is called; the returned value is a copy that callers may modify.
//
// Example:
//
//	e, err := ticker.Earnings()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, q := range e.Quarterly {
//	    if q.Earnings != nil {
//	        fmt.Printf("%s: %.0f %s\n", q.Quarter, *q.Earnings, e.FinancialCurrency)
//	    }
//	}
func (t *Ticker) Earnings() (*models.Earnings, error) {
	t.mu.RLock()
	cached, gen := t.earningsCache, t.cacheGeneration
	t.mu.RUnlock()
	if cached != nil {
		return cloneEarnings(cached), nil
	}

	data, err := t.fetchQuoteSummary([]string{"earnings"})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch earnings: %w", err)
	}
	earnings := parseEarnings(data)

	t.mu.Lock()
	if t.cacheGeneration == gen {
		t.earningsCache = earnings
	}
	t.mu.Unlock()

	return cloneEarnings(earnings), nil
}

// parseEarnings converts the quoteSummary result into models.Earnings. A
// missing or malformed module yields an empty result.
func parseEarnings(data map[string]interface{}) *models.Earnings {
	result := &models.Earnings{
		FinancialCurrency: "USD",
		Yearly:            []models.YearlyEarnings{},
		Quarterly:         []models.QuarterlyEarnings{},
	}
	module, ok := data["earnings"].(map[string]interface{})
	if !ok {
		return result
	}
	if cur := getNestedString(module, "financialCurrency"); cur != "" {
		result.FinancialCurrency = cur
	}
	chart, ok := module["financialsChart"].(map[string]interface{})
	if !ok {
		return result
	}

	if rows, ok := chart["yearly"].([]interface{}); ok {
		for _, r := range rows {
			row, ok := r.(map[string]interface{})
			if !ok {
				continue
			}
			year, ok := earningsYear(row["date"])
			if !ok {
				continue
			}
			result.Yearly = append(result.Yearly, models.YearlyEarnings{
				Year:         year,
				Revenue:      getNestedFloatPtr(row, "revenue"),
				Earnings:     getNestedFloatPtr(row, "earnings"),
				ProfitMargin: getNestedFloatPtr(row, "profitMargin"),
			})
		}
	}

	if rows, ok := chart["quarterly"].([]interface{}); ok {
		for _, r := range rows {
			row, ok := r.(map[string]interface{})
			if !ok {
				continue
			}
			quarter := getNestedString(row, "date")
			if quarter == "" {
				continue
			}
			result.Quarterly = append(result.Quarterly, models.QuarterlyEarnings{
				Quarter:       quarter,
				FiscalQuarter: getNestedString(row, "fiscalQuarter"),
				Revenue:       getNestedFloatPtr(row, "revenue"),
				Earnings:      getNestedFloatPtr(row, "earnings"),
				ProfitMargin:  getNestedFloatPtr(row, "profitMargin"),
			})
		}
	}
	return result
}

// earningsYear reads a yearly row label that may be a number, a numeric
// string or a {"raw": ...} wrapper.
func earningsYear(v interface{}) (int, bool) {
	switch d := v.(type) {
	case float64:
		return int(d), true
	case string:
		n, err := strconv.Atoi(d)
		return n, err == nil
	case map[string]interface{}:
		return earningsYear(d["raw"])
	}
	return 0, false
}

func cloneEarnings(e *models.Earnings) *models.Earnings {
	c := &models.Earnings{
		FinancialCurrency: e.FinancialCurrency,
		Yearly:            make([]models.YearlyEarnings, len(e.Yearly)),
		Quarterly:         make([]models.QuarterlyEarnings, len(e.Quarterly)),
	}
	for i, y := range e.Yearly {
		y.Revenue, y.Earnings, y.ProfitMargin = copyFloatPtr(y.Revenue), copyFloatPtr(y.Earnings), copyFloatPtr(y.ProfitMargin)
		c.Yearly[i] = y
	}
	for i, q := range e.Quarterly {
		q.Revenue, q.Earnings, q.ProfitMargin = copyFloatPtr(q.Revenue), copyFloatPtr(q.Earnings), copyFloatPtr(q.ProfitMargin)
		c.Quarterly[i] = q
	}
	return c
}

func copyFloatPtr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
