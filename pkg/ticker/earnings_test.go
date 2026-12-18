package ticker

import (
	"strings"
	"sync"
	"testing"
)

const upstreamEarningsModule = `{"financialCurrency":"USD","financialsChart":{
 "yearly":[{"date":2024,"revenue":100,"earnings":25,"profitMargin":0.25},
           {"date":2025,"revenue":120,"earnings":30,"profitMargin":0.25}],
 "quarterly":[{"date":"4Q2025","fiscalQuarter":"1Q2026","revenue":40,"earnings":11,"profitMargin":0.275}]}}`

func TestEarnings(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("earnings", 200, quoteSummaryBody("earnings", upstreamEarningsModule))
	tkr := newFakeAnalysisTicker(t, fake)

	e, err := tkr.Earnings()
	if err != nil {
		t.Fatalf("Earnings: %v", err)
	}
	if e.FinancialCurrency != "USD" {
		t.Errorf("currency = %q", e.FinancialCurrency)
	}
	if len(e.Yearly) != 2 || e.Yearly[1].Year != 2025 {
		t.Fatalf("yearly = %+v", e.Yearly)
	}
	assertFloat(t, "yearly revenue", *e.Yearly[1].Revenue, 120)
	assertFloat(t, "yearly margin", *e.Yearly[0].ProfitMargin, 0.25)
	if len(e.Quarterly) != 1 {
		t.Fatalf("quarterly = %+v", e.Quarterly)
	}
	q := e.Quarterly[0]
	if q.Quarter != "4Q2025" || q.FiscalQuarter != "1Q2026" {
		t.Errorf("quarter row = %+v", q)
	}
	assertFloat(t, "quarterly earnings", *q.Earnings, 11)
	assertFloat(t, "quarterly margin", *q.ProfitMargin, 0.275)

	// Second call is served from the cache (single request) and is a copy.
	*e.Yearly[0].Revenue = -1
	e2, err := tkr.Earnings()
	if err != nil {
		t.Fatal(err)
	}
	assertFloat(t, "cached revenue", *e2.Yearly[0].Revenue, 100)
	if n := fake.count("earnings"); n != 1 {
		t.Errorf("requests = %d, want 1", n)
	}

	tkr.ClearCache()
	if _, err := tkr.Earnings(); err != nil {
		t.Fatal(err)
	}
	if n := fake.count("earnings"); n != 2 {
		t.Errorf("requests after ClearCache = %d, want 2", n)
	}
}

func TestEarningsMissingOrEmptyModule(t *testing.T) {
	bodies := map[string]string{
		"missing module": `{"quoteSummary":{"result":[{}],"error":null}}`,
		"empty module":   quoteSummaryBody("earnings", `{}`),
		"empty chart":    quoteSummaryBody("earnings", `{"financialCurrency":"EUR","financialsChart":{"yearly":[],"quarterly":[]}}`),
		"null chart":     quoteSummaryBody("earnings", `{"financialsChart":null}`),
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			fake := newFakeQuoteSummary()
			fake.set("earnings", 200, body)
			e, err := newFakeAnalysisTicker(t, fake).Earnings()
			if err != nil {
				t.Fatalf("Earnings: %v", err)
			}
			if e.Yearly == nil || e.Quarterly == nil || len(e.Yearly)+len(e.Quarterly) != 0 {
				t.Errorf("want empty non-nil slices, got %+v", e)
			}
			want := "USD"
			if name == "empty chart" {
				want = "EUR"
			}
			if e.FinancialCurrency != want {
				t.Errorf("currency = %q, want %q", e.FinancialCurrency, want)
			}
		})
	}
}

func TestEarningsRawWrappedAndPartialRows(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("earnings", 200, quoteSummaryBody("earnings", `{"financialsChart":{
 "yearly":[{"date":{"raw":2023},"revenue":{"raw":5,"fmt":"5"}},{"date":"bad"},"junk"],
 "quarterly":[{"date":"1Q2024"},{"revenue":1}]}}`))
	e, err := newFakeAnalysisTicker(t, fake).Earnings()
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Yearly) != 1 || e.Yearly[0].Year != 2023 || e.Yearly[0].Earnings != nil {
		t.Fatalf("yearly = %+v", e.Yearly)
	}
	assertFloat(t, "raw revenue", *e.Yearly[0].Revenue, 5)
	if len(e.Quarterly) != 1 || e.Quarterly[0].FiscalQuarter != "" || e.Quarterly[0].Revenue != nil {
		t.Fatalf("quarterly = %+v", e.Quarterly)
	}
}

func TestEarningsErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"http error":    {500, `{}`},
		"bad json":      {200, `not json`},
		"no quoteSumm.": {200, `{}`},
		"no result":     {200, `{"quoteSummary":{"result":[],"error":null}}`},
	} {
		t.Run(name, func(t *testing.T) {
			fake := newFakeQuoteSummary()
			fake.set("earnings", tc.status, tc.body)
			e, err := newFakeAnalysisTicker(t, fake).Earnings()
			if err == nil || e != nil {
				t.Fatalf("want error, got %v, %v", e, err)
			}
			if !strings.Contains(err.Error(), "failed to fetch earnings") {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestEarningsConcurrent(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("earnings", 200, quoteSummaryBody("earnings", upstreamEarningsModule))
	tkr := newFakeAnalysisTicker(t, fake)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%5 == 0 {
				tkr.ClearCache()
			}
			e, err := tkr.Earnings()
			if err != nil || len(e.Yearly) != 2 {
				t.Errorf("Earnings: %v %v", e, err)
			}
		}(i)
	}
	wg.Wait()
}
