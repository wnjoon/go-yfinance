package ticker

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/wnjoon/go-yfinance/internal/endpoints"
	"github.com/wnjoon/go-yfinance/pkg/models"
)

// runEPSV2Scenario mirrors upstream _run_eps_v2_scenario: a fake Yahoo where
// the TotalRevenue, DilutedEPS and DividendPerShare dataIdV2 codes have data
// and every other type is empty (meta only). The legacy DilutedEPS /
// TotalRevenue rows have data only if legacyEPS / legacyRevenue.
func runEPSV2Scenario(t *testing.T, legacyEPS, chunked, legacyRevenue bool) (*models.FinancialStatement, []string) {
	t.Helper()
	tkr, err := New("INFY.NS")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	tkr.setFinancialsChunked(chunked)

	var requested []string
	getter := func(_ string, params url.Values) (string, error) {
		typeParam := params.Get("type")
		requested = append(requested, typeParam)
		var result []string
		for _, kf := range strings.Split(typeParam, ",") {
			entry := fmt.Sprintf(`"meta":{"symbol":["INFY.NS"],"type":[%q]}`, kf)
			switch {
			case kf == "annualTotalRevenue" && legacyRevenue:
				entry += fmt.Sprintf(`,%q:[{"asOfDate":"2024-03-31","reportedValue":{"raw":18.5e9}},{"asOfDate":"2025-03-31","reportedValue":{"raw":19.3e9}}]`, kf)
			case kf == "EQ2CG_12M":
				entry += fmt.Sprintf(`,%q:[{"dataIdV2":"EQ2CG","asOfDate":"2024-03-31","currencyCode":"INR","restatedValue":{"raw":18.5e9}},{"dataIdV2":"EQ2CG","asOfDate":"2025-03-31","restatedValue":{"raw":19.3e9}}]`, kf)
			case kf == "annualDilutedEPS" && legacyEPS:
				entry += fmt.Sprintf(`,%q:[{"asOfDate":"2024-03-31","reportedValue":{"raw":6.08}},{"asOfDate":"2025-03-31","reportedValue":{"raw":7.46}}]`, kf)
			case kf == "EQ4P8_12M":
				entry += fmt.Sprintf(`,%q:[{"asOfDate":"2023-03-31","restatedValue":{"raw":0.70}},{"asOfDate":"2024-03-31","restatedValue":{"raw":0.76}},{"asOfDate":"2025-03-31","restatedValue":{"raw":0.80}}]`, kf)
			case kf == "EQNN0_12M":
				entry += fmt.Sprintf(`,%q:[{"asOfDate":"2024-03-31","restatedValue":{"raw":0.43}},{"asOfDate":"2025-03-31","restatedValue":{"raw":0.49}}]`, kf)
			}
			result = append(result, "{"+entry+"}")
		}
		return `{"timeseries":{"result":[` + strings.Join(result, ",") + `]}}`, nil
	}

	stmt, err := tkr.fetchFinancialsWithGetter("income", "annual", getter)
	if err != nil {
		t.Fatalf("fetchFinancialsWithGetter: %v", err)
	}
	return stmt, requested
}

func latestValueOn(t *testing.T, stmt *models.FinancialStatement, key, date string) float64 {
	t.Helper()
	d, _ := time.Parse("2006-01-02", date)
	for _, it := range stmt.Data[key] {
		if it.AsOfDate.Equal(d) {
			return it.Value
		}
	}
	t.Fatalf("%s has no point on %s: %+v", key, date, stmt.Data[key])
	return 0
}

func TestIncomeStatementEPSV2Fallback(t *testing.T) {
	stmt, requested := runEPSV2Scenario(t, false, false, true)
	if len(requested) != 1 {
		t.Fatalf("dataIdV2 codes must be fetched in the same request, got %d requests", len(requested))
	}
	if !strings.Contains(requested[0], "EQ4P8_12M") {
		t.Fatalf("EPS code not requested: %s", requested[0])
	}
	if got := latestValueOn(t, stmt, "DilutedEPS", "2025-03-31"); got != 0.80 {
		t.Errorf("DilutedEPS 2025 = %v", got)
	}
	if got := latestValueOn(t, stmt, "DilutedEPS", "2024-03-31"); got != 0.76 {
		t.Errorf("DilutedEPS 2024 = %v", got)
	}
	if _, ok := stmt.Data["TotalRevenue"]; !ok {
		t.Error("legacy TotalRevenue missing")
	}
	if _, ok := stmt.Data["BasicEPS"]; ok {
		t.Error("codes with no data must not add empty rows")
	}
	for key := range stmt.Data {
		if strings.HasPrefix(key, "EQ") {
			t.Errorf("code leaked as a row: %s", key)
		}
	}
	if len(stmt.Dates) != 3 {
		t.Errorf("dates = %v, want 3 (v2 dates added for filled rows)", stmt.Dates)
	}
}

func TestIncomeStatementTotalRevenueV2Fallback(t *testing.T) {
	stmt, requested := runEPSV2Scenario(t, false, false, false)
	if len(requested) != 1 {
		t.Fatalf("got %d requests", len(requested))
	}
	if got := latestValueOn(t, stmt, "TotalRevenue", "2025-03-31"); got != 19.3e9 {
		t.Errorf("TotalRevenue 2025 = %v", got)
	}
	if stmt.Currency != "INR" {
		t.Errorf("currency = %q, want INR from the v2 point", stmt.Currency)
	}
	if got := latestValueOn(t, stmt, "DilutedEPS", "2025-03-31"); got != 0.80 {
		t.Errorf("DilutedEPS 2025 = %v", got)
	}
}

func TestIncomeStatementDividendPerShareV2Fallback(t *testing.T) {
	stmt, _ := runEPSV2Scenario(t, false, false, true)
	if got := latestValueOn(t, stmt, "DividendPerShare", "2025-03-31"); got != 0.49 {
		t.Errorf("DividendPerShare 2025 = %v", got)
	}
	if got := latestValueOn(t, stmt, "DividendPerShare", "2024-03-31"); got != 0.43 {
		t.Errorf("DividendPerShare 2024 = %v", got)
	}
}

func TestIncomeStatementV2IgnoredWhenLegacyPresent(t *testing.T) {
	stmt, requested := runEPSV2Scenario(t, true, false, true)
	if len(requested) != 1 {
		t.Fatalf("got %d requests", len(requested))
	}
	if got := latestValueOn(t, stmt, "DilutedEPS", "2025-03-31"); got != 7.46 {
		t.Errorf("DilutedEPS 2025 = %v, legacy must win", got)
	}
	if got := latestValueOn(t, stmt, "DilutedEPS", "2024-03-31"); got != 6.08 {
		t.Errorf("DilutedEPS 2024 = %v, legacy must win", got)
	}
	if len(stmt.Data["DilutedEPS"]) != 2 {
		t.Errorf("v2-only date leaked into a legacy row: %+v", stmt.Data["DilutedEPS"])
	}
	for _, d := range stmt.Dates {
		if d.Year() == 2023 {
			t.Error("a date only the dataIdV2 code has must not add a date")
		}
	}
}

func TestIncomeStatementEPSV2FallbackChunked(t *testing.T) {
	stmt, requested := runEPSV2Scenario(t, false, true, true)
	n := 0
	for _, r := range requested {
		if strings.Contains(r, "EQ4P8_12M") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("EPS code requested %d times", n)
	}
	if got := latestValueOn(t, stmt, "DilutedEPS", "2025-03-31"); got != 0.80 {
		t.Errorf("DilutedEPS 2025 = %v", got)
	}
}

func TestFinancialsV2PointsWithoutRawSkipped(t *testing.T) {
	tkr, err := New("MSFT")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	getter := func(_ string, params url.Values) (string, error) {
		var result []string
		for _, kf := range strings.Split(params.Get("type"), ",") {
			entry := fmt.Sprintf(`{"meta":{"type":[%q]}`, kf)
			switch kf {
			case "EQ4P8_12M": // no raw anywhere -> no row
				entry += fmt.Sprintf(`,%q:[{"asOfDate":"2024-03-31","restatedValue":{"fmt":"-"}},{"asOfDate":"2025-03-31"}]`, kf)
			case "EQBQ4_12M": // one valid, one without raw, one without a date
				entry += fmt.Sprintf(`,%q:[{"asOfDate":"2024-03-31","restatedValue":{"fmt":"-"}},{"asOfDate":"2025-03-31","restatedValue":{"raw":0}},{"restatedValue":{"raw":9}}]`, kf)
			}
			result = append(result, entry+"}")
		}
		return `{"timeseries":{"result":[` + strings.Join(result, ",") + `]}}`, nil
	}
	stmt, err := tkr.fetchFinancialsWithGetter("income", "annual", getter)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if _, ok := stmt.Data["DilutedEPS"]; ok {
		t.Errorf("DilutedEPS must not be created from points without raw: %+v", stmt.Data["DilutedEPS"])
	}
	items := stmt.Data["BasicEPS"]
	if len(items) != 1 || items[0].Value != 0 || items[0].AsOfDate.Year() != 2025 {
		t.Errorf("BasicEPS should keep only the real raw=0 point, got %+v", items)
	}
}

func TestFinancialsV2SuffixAndScope(t *testing.T) {
	cases := map[string]string{"annual": "_12M", "quarterly": "_3M", "trailing": "_TTM"}
	for freq, suffix := range cases {
		var requested string
		tkr, _ := New("MSFT")
		getter := func(_ string, params url.Values) (string, error) {
			requested = params.Get("type")
			return financialsPayloadForTypes(requested), nil
		}
		if _, err := tkr.fetchFinancialsWithGetter("income", freq, getter); err != nil {
			t.Fatalf("%s: %v", freq, err)
		}
		for key, code := range financialsV2FallbackKeys {
			if want := code + suffix; !strings.Contains(requested, want) {
				t.Errorf("%s: %s (%s) not requested", freq, key, want)
			}
		}
	}

	for _, st := range []string{"balance-sheet", "cash-flow"} {
		var requested string
		tkr, _ := New("MSFT")
		getter := func(_ string, params url.Values) (string, error) {
			requested = params.Get("type")
			return financialsPayloadForTypes(requested), nil
		}
		if _, err := tkr.fetchFinancialsWithGetter(st, "annual", getter); err != nil {
			t.Fatalf("%s: %v", st, err)
		}
		for _, code := range financialsV2FallbackKeys {
			if strings.Contains(requested, code) {
				t.Errorf("%s must not request v2 code %s", st, code)
			}
		}
	}
}

func TestIncomeStatementKeysIncludeDividendPerShare(t *testing.T) {
	for _, k := range endpoints.IncomeStatementKeys {
		if k == "DividendPerShare" {
			return
		}
	}
	t.Error("IncomeStatementKeys must include DividendPerShare")
}

func TestFinancialsCacheTrailingSeparateFromQuarterly(t *testing.T) {
	cache := &financialsCache{}
	for name, slot := range map[string]func(string) **models.FinancialStatement{
		"income": cache.incomeSlot, "balance": cache.balanceSlot, "cashflow": cache.cashFlowSlot,
	} {
		seen := map[**models.FinancialStatement]string{}
		for _, freq := range []string{"annual", "quarterly", "trailing"} {
			p := slot(freq)
			if p == nil {
				t.Fatalf("%s/%s: nil slot", name, freq)
			}
			if prev, dup := seen[p]; dup {
				t.Errorf("%s: %s shares a cache slot with %s", name, freq, prev)
			}
			seen[p] = freq
		}
		if slot("bogus") != nil {
			t.Errorf("%s: unknown frequency must have no slot", name)
		}
	}
}

func TestStatementsTrailingAndQuarterlyDoNotCollide(t *testing.T) {
	for _, order := range [][]string{{"quarterly", "trailing"}, {"trailing", "quarterly"}} {
		tkr, err := New("MSFT")
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		// Pre-populate the cache the way a successful fetch does.
		got := map[string]*models.FinancialStatement{}
		for _, freq := range order {
			stmt := models.NewFinancialStatement()
			stmt.Currency = freq
			tkr.initFinancialsCache()
			*tkr.financialsCache.incomeSlot(freq) = stmt
			*tkr.financialsCache.balanceSlot(freq) = stmt
			*tkr.financialsCache.cashFlowSlot(freq) = stmt
		}
		for _, freq := range order {
			for name, fn := range map[string]func(string) (*models.FinancialStatement, error){
				"income": tkr.IncomeStatement, "balance": tkr.BalanceSheet, "cashflow": tkr.CashFlow,
			} {
				s, err := fn(freq)
				if err != nil {
					t.Fatalf("%s(%s): %v", name, freq, err)
				}
				got[name+freq] = s
				if s.Currency != freq {
					t.Errorf("order %v: %s(%s) returned %q data", order, name, freq, s.Currency)
				}
			}
		}
	}
}

func TestFinancialsTrailingAndQuarterlyFetchOwnData(t *testing.T) {
	// End to end through the fetch path: each frequency requests its own
	// prefix, and results are kept apart whatever the call order.
	for _, order := range [][]string{{"quarterly", "trailing"}, {"trailing", "quarterly"}} {
		tkr, _ := New("MSFT")
		for _, freq := range order {
			getter := func(_ string, params url.Values) (string, error) {
				if !strings.Contains(params.Get("type"), freq+"TotalRevenue") {
					return "", fmt.Errorf("unexpected types for %s: %s", freq, params.Get("type"))
				}
				return financialsPayloadForTypes(params.Get("type")), nil
			}
			stmt, err := tkr.fetchFinancialsWithGetter("income", freq, getter)
			if err != nil {
				t.Fatalf("%s: %v", freq, err)
			}
			tkr.initFinancialsCache()
			*tkr.financialsCache.incomeSlot(freq) = stmt
		}
		q, _ := tkr.IncomeStatement("quarterly")
		tr, _ := tkr.IncomeStatement("trailing")
		if q == tr || q == nil || tr == nil {
			t.Errorf("order %v: quarterly and trailing must be distinct cached statements", order)
		}
	}
}

func TestFinancialsV2ItemClassificationByCodeKey(t *testing.T) {
	// Entries without meta.type are still classified by the presence of the code key.
	var body map[string]interface{}
	_ = json.Unmarshal([]byte(`{"EQ2CG_12M":[{"asOfDate":"2025-03-31","restatedValue":{"raw":5}}]}`), &body)
	if !isFinancialsV2Item(body, map[string]string{"EQ2CG_12M": "TotalRevenue"}) {
		t.Error("expected code-key classification")
	}
}

func TestFinancialsV2CodesRequestedAcrossChunks(t *testing.T) {
	tkr, err := New("MSFT")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	tkr.setFinancialsChunked(true)
	keys := make([]string, 125)
	for i := range keys {
		keys[i] = fmt.Sprintf("Key%d", i)
	}
	var requests []string
	getter := func(_ string, params url.Values) (string, error) {
		requests = append(requests, params.Get("type"))
		return financialsPayloadForTypes(params.Get("type")), nil
	}
	if _, err := tkr.fetchFinancialsWithParams("https://example.test/timeseries/MSFT", financialsTestParams(), "annual", keys, financialsV2FallbackKeys, getter); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	all := strings.Join(requests, ",")
	for _, code := range financialsV2FallbackKeys {
		if got := strings.Count(all, code+"_12M"); got != 1 {
			t.Errorf("%s requested %d times", code, got)
		}
	}
	if len(requests) != 3 {
		t.Errorf("expected 3 chunks for 131 types, got %d", len(requests))
	}
}
