package ticker

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/wnjoon/go-yfinance/internal/endpoints"
	"github.com/wnjoon/go-yfinance/pkg/client"
	"github.com/wnjoon/go-yfinance/pkg/models"
)

// financialsCache stores cached financial statements.
type financialsCache struct {
	incomeAnnual      *models.FinancialStatement
	incomeQuarterly   *models.FinancialStatement
	incomeTrailing    *models.FinancialStatement
	balanceAnnual     *models.FinancialStatement
	balanceQuarterly  *models.FinancialStatement
	balanceTrailing   *models.FinancialStatement
	cashFlowAnnual    *models.FinancialStatement
	cashFlowQuarterly *models.FinancialStatement
	cashFlowTrailing  *models.FinancialStatement
}

// incomeSlot returns the cache slot for the income statement of freq, or nil
// for an unknown frequency.
func (c *financialsCache) incomeSlot(freq string) **models.FinancialStatement {
	switch freq {
	case "annual":
		return &c.incomeAnnual
	case "quarterly":
		return &c.incomeQuarterly
	case "trailing":
		return &c.incomeTrailing
	}
	return nil
}

func (c *financialsCache) balanceSlot(freq string) **models.FinancialStatement {
	switch freq {
	case "annual":
		return &c.balanceAnnual
	case "quarterly":
		return &c.balanceQuarterly
	case "trailing":
		return &c.balanceTrailing
	}
	return nil
}

func (c *financialsCache) cashFlowSlot(freq string) **models.FinancialStatement {
	switch freq {
	case "annual":
		return &c.cashFlowAnnual
	case "quarterly":
		return &c.cashFlowQuarterly
	case "trailing":
		return &c.cashFlowTrailing
	}
	return nil
}

const financialsChunkKeys = 60

type financialsPayloadGetter func(apiURL string, params url.Values) (string, error)

// IncomeStatement returns the income statement data.
//
// Parameters:
//   - freq: "annual", "yearly", "quarterly", or "trailing" (default: "annual")
//
// Note: "yearly" is accepted as an alias for "annual" for Python yfinance compatibility.
//
// The returned [models.FinancialStatement] contains fields like TotalRevenue, GrossProfit,
// OperatingIncome, NetIncome, EBITDA, BasicEPS, and DilutedEPS.
//
// Example:
//
//	income, err := ticker.IncomeStatement("annual")
//	if revenue, ok := income.GetLatest("TotalRevenue"); ok {
//	    fmt.Printf("Revenue: %.2f\n", revenue)
//	}
func (t *Ticker) IncomeStatement(freq string) (*models.FinancialStatement, error) {
	freq = normalizeFrequency(freq)

	// Check cache
	if t.financialsCache != nil {
		if slot := t.financialsCache.incomeSlot(freq); slot != nil && *slot != nil {
			return *slot, nil
		}
	}

	stmt, err := t.fetchFinancials("income", freq)
	if err != nil {
		return nil, err
	}

	// Cache result
	t.initFinancialsCache()
	if slot := t.financialsCache.incomeSlot(freq); slot != nil {
		*slot = stmt
	}

	return stmt, nil
}

// BalanceSheet returns the balance sheet data.
//
// Parameters:
//   - freq: "annual", "yearly", "quarterly", or "trailing" (default: "annual")
//
// Note: "yearly" is accepted as an alias for "annual" for Python yfinance compatibility.
//
// The returned [models.FinancialStatement] contains fields like TotalAssets, TotalLiabilities,
// TotalEquity, CashAndCashEquivalents, TotalDebt, and WorkingCapital.
//
// Example:
//
//	balance, err := ticker.BalanceSheet("quarterly")
//	if assets, ok := balance.GetLatest("TotalAssets"); ok {
//	    fmt.Printf("Total Assets: %.2f\n", assets)
//	}
func (t *Ticker) BalanceSheet(freq string) (*models.FinancialStatement, error) {
	freq = normalizeFrequency(freq)

	// Check cache
	if t.financialsCache != nil {
		if slot := t.financialsCache.balanceSlot(freq); slot != nil && *slot != nil {
			return *slot, nil
		}
	}

	stmt, err := t.fetchFinancials("balance-sheet", freq)
	if err != nil {
		return nil, err
	}

	// Cache result
	t.initFinancialsCache()
	if slot := t.financialsCache.balanceSlot(freq); slot != nil {
		*slot = stmt
	}

	return stmt, nil
}

// CashFlow returns the cash flow statement data.
//
// Parameters:
//   - freq: "annual", "yearly", "quarterly", or "trailing" (default: "annual")
//
// Note: "yearly" is accepted as an alias for "annual" for Python yfinance compatibility.
//
// The returned [models.FinancialStatement] contains fields like OperatingCashFlow,
// InvestingCashFlow, FinancingCashFlow, FreeCashFlow, and CapitalExpenditure.
//
// Example:
//
//	cashFlow, err := ticker.CashFlow("annual")
//	if fcf, ok := cashFlow.GetLatest("FreeCashFlow"); ok {
//	    fmt.Printf("Free Cash Flow: %.2f\n", fcf)
//	}
func (t *Ticker) CashFlow(freq string) (*models.FinancialStatement, error) {
	freq = normalizeFrequency(freq)

	// Check cache
	if t.financialsCache != nil {
		if slot := t.financialsCache.cashFlowSlot(freq); slot != nil && *slot != nil {
			return *slot, nil
		}
	}

	stmt, err := t.fetchFinancials("cash-flow", freq)
	if err != nil {
		return nil, err
	}

	// Cache result
	t.initFinancialsCache()
	if slot := t.financialsCache.cashFlowSlot(freq); slot != nil {
		*slot = stmt
	}

	return stmt, nil
}

// initFinancialsCache initializes the financials cache if nil.
func (t *Ticker) initFinancialsCache() {
	if t.financialsCache == nil {
		t.financialsCache = &financialsCache{}
	}
}

// normalizeFrequency normalizes frequency parameter to match API expectations.
// Accepts "yearly" as alias for "annual" for Python yfinance compatibility.
func normalizeFrequency(freq string) string {
	switch freq {
	case "yearly":
		return "annual"
	case "":
		return "annual"
	default:
		return freq
	}
}

// fetchFinancials fetches financial data from the timeseries API.
func (t *Ticker) fetchFinancials(statementType, freq string) (*models.FinancialStatement, error) {
	return t.fetchFinancialsWithGetter(statementType, freq, t.fetchFinancialsBody)
}

func (t *Ticker) fetchFinancialsWithGetter(statementType, freq string, getter financialsPayloadGetter) (*models.FinancialStatement, error) {
	keys, prefix, err := financialKeysAndPrefix(statementType, freq)
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("%s/%s", endpoints.FundamentalsURL, t.symbol)
	baseParams, err := t.financialsBaseParams()
	if err != nil {
		return nil, err
	}
	return t.fetchFinancialsWithParams(apiURL, baseParams, prefix, keys, financialsV2Keys(statementType), getter)
}

// fetchFinancialsWithParams requests the legacy keys plus the dataIdV2 codes
// of v2Keys (legacy key -> code) in the same request set. The v2 results only
// fill statement rows that are missing from the legacy results.
func (t *Ticker) fetchFinancialsWithParams(apiURL string, baseParams url.Values, prefix string, keys []string, v2Keys map[string]string, getter financialsPayloadGetter) (*models.FinancialStatement, error) {
	codeToKey := financialsV2CodeToKey(prefix, v2Keys)
	types := financialsRequestTypes(prefix, keys, codeToKey)

	var result []interface{}
	var err error
	if t.financialsChunkedEnabled() {
		result, err = t.fetchFinancialsChunked(apiURL, baseParams, types, getter)
		if err != nil {
			t.setFinancialsChunked(false)
			return nil, err
		}
		return t.parseFinancialsResultWithV2(result, prefix, codeToKey), nil
	}

	// Even when len(types) > financialsChunkKeys (now the case for every
	// statement) the single request is tried first, as in Python yfinance
	// 1.9.0: going straight to chunked mode would make every healthy
	// connection pay 2-3 requests per statement to spare the rare
	// NAT/proxy that drops the long URL, and the sticky chunked fallback below
	// already limits that cost to one failed request per Ticker.
	result, err = t.fetchFinancialsSingle(apiURL, baseParams, types, getter)
	if err == nil {
		return t.parseFinancialsResultWithV2(result, prefix, codeToKey), nil
	}

	t.setFinancialsChunked(true)
	result, chunkErr := t.fetchFinancialsChunked(apiURL, baseParams, types, getter)
	if chunkErr != nil {
		t.setFinancialsChunked(false)
		return nil, chunkErr
	}
	return t.parseFinancialsResultWithV2(result, prefix, codeToKey), nil
}

// financialsV2Suffix maps the legacy timescale prefix to the dataIdV2 period suffix.
var financialsV2Suffix = map[string]string{"annual": "12M", "quarterly": "3M", "trailing": "TTM"}

// financialsV2FallbackKeys maps legacy income statement keys to the dataIdV2
// codes Yahoo still serves when the legacy row comes back empty
// (Python yfinance 1.9.0 fundamentals_v2_fallback_keys["financials"]).
var financialsV2FallbackKeys = map[string]string{
	"TotalRevenue":         "EQ2CG",
	"DilutedEPS":           "EQ4P8",
	"BasicEPS":             "EQBQ4",
	"DilutedAverageShares": "EQAFC",
	"BasicAverageShares":   "EQEZO",
	"DividendPerShare":     "EQNN0",
}

// financialsV2Keys returns the dataIdV2 fallback map for a statement type
// (only the income statement has one).
func financialsV2Keys(statementType string) map[string]string {
	if statementType == "income" {
		return financialsV2FallbackKeys
	}
	return nil
}

// financialsV2CodeToKey returns "<code>_<suffix>" -> legacy key for a timescale prefix.
func financialsV2CodeToKey(prefix string, v2Keys map[string]string) map[string]string {
	suffix, ok := financialsV2Suffix[prefix]
	if !ok || len(v2Keys) == 0 {
		return nil
	}
	out := make(map[string]string, len(v2Keys))
	for key, code := range v2Keys {
		out[code+"_"+suffix] = key
	}
	return out
}

// financialsRequestTypes returns the prefixed legacy types followed by the
// dataIdV2 types in a stable order.
func financialsRequestTypes(prefix string, keys []string, codeToKey map[string]string) []string {
	types := prefixedFinancialKeys(prefix, keys)
	v2Types := make([]string, 0, len(codeToKey))
	for code := range codeToKey {
		v2Types = append(v2Types, code)
	}
	sort.Strings(v2Types)
	return append(types, v2Types...)
}

func financialKeysAndPrefix(statementType, freq string) ([]string, string, error) {
	var keys []string
	switch statementType {
	case "income":
		keys = endpoints.IncomeStatementKeys
	case "balance-sheet":
		keys = endpoints.BalanceSheetKeys
	case "cash-flow":
		keys = endpoints.CashFlowKeys
	default:
		return nil, "", fmt.Errorf("invalid statement type: %s", statementType)
	}

	var prefix string
	switch freq {
	case "annual":
		prefix = "annual"
	case "quarterly":
		prefix = "quarterly"
	case "trailing":
		prefix = "trailing"
	default:
		return nil, "", fmt.Errorf("invalid frequency: %s", freq)
	}
	return keys, prefix, nil
}

func (t *Ticker) financialsBaseParams() (url.Values, error) {
	params := url.Values{}
	params.Set("symbol", t.symbol)

	// Set time range (from 2016 to now, same as Python yfinance)
	start := time.Date(2016, 12, 31, 0, 0, 0, 0, time.UTC)
	end := time.Now()
	params.Set("period1", fmt.Sprintf("%d", start.Unix()))
	params.Set("period2", fmt.Sprintf("%d", end.Unix()))

	return params, nil
}

func (t *Ticker) fetchFinancialsSingle(apiURL string, baseParams url.Values, types []string, getter financialsPayloadGetter) ([]interface{}, error) {
	params := cloneURLValues(baseParams)
	params.Set("type", strings.Join(types, ","))

	body, err := getter(apiURL, params)
	if err != nil {
		return nil, err
	}
	return financialsResultItems(body)
}

func (t *Ticker) fetchFinancialsChunked(apiURL string, baseParams url.Values, types []string, getter financialsPayloadGetter) ([]interface{}, error) {
	result := make([]interface{}, 0, len(types))
	for i := 0; i < len(types); i += financialsChunkKeys {
		end := i + financialsChunkKeys
		if end > len(types) {
			end = len(types)
		}

		params := cloneURLValues(baseParams)
		params.Set("type", strings.Join(types[i:end], ","))
		body, err := getter(apiURL, params)
		if err != nil {
			return nil, err
		}
		chunkResult, err := financialsResultItems(body)
		if err != nil {
			return nil, err
		}
		result = append(result, chunkResult...)
	}
	return result, nil
}

func (t *Ticker) fetchFinancialsBody(apiURL string, params url.Values) (string, error) {
	resp, err := t.auth.GetWithCrumb(apiURL, params)
	if err != nil {
		return "", fmt.Errorf("failed to fetch financials: %w", err)
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	return resp.Body, nil
}

func prefixedFinancialKeys(prefix string, keys []string) []string {
	typeParams := make([]string, len(keys))
	for i, key := range keys {
		typeParams[i] = prefix + key
	}
	return typeParams
}

func cloneURLValues(values url.Values) url.Values {
	cloned := make(url.Values, len(values))
	for key, vals := range values {
		cloned[key] = append([]string{}, vals...)
	}
	return cloned
}

func financialsResultItems(body string) ([]interface{}, error) {
	var rawResp map[string]interface{}
	if err := json.Unmarshal([]byte(body), &rawResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	timeseries, ok := rawResp["timeseries"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid response: missing timeseries")
	}

	if errObj, ok := timeseries["error"]; ok && errObj != nil {
		return nil, fmt.Errorf("API error in response")
	}

	result, ok := timeseries["result"].([]interface{})
	if !ok || len(result) == 0 {
		return nil, fmt.Errorf("invalid response: missing result")
	}

	return result, nil
}

// parseFinancialsResultWithV2 parses the legacy results and then fills the
// keys missing from them using the dataIdV2 results (codeToKey: code type ->
// legacy key). Legacy data always wins.
func (t *Ticker) parseFinancialsResultWithV2(result []interface{}, prefix string, codeToKey map[string]string) *models.FinancialStatement {
	legacy := make([]interface{}, 0, len(result))
	var v2 []map[string]interface{}
	for _, item := range result {
		itemMap, ok := item.(map[string]interface{})
		if ok && isFinancialsV2Item(itemMap, codeToKey) {
			v2 = append(v2, itemMap)
			continue
		}
		legacy = append(legacy, item)
	}

	stmt, allDates := t.parseFinancialsResultDates(legacy, prefix)
	fillFinancialsFromV2(stmt, allDates, v2, codeToKey)
	finalizeFinancialsDates(stmt, allDates)
	return stmt
}

// isFinancialsV2Item reports whether a timeseries result entry belongs to a
// dataIdV2 code, by meta.type or by the presence of the code key.
func isFinancialsV2Item(item map[string]interface{}, codeToKey map[string]string) bool {
	if len(codeToKey) == 0 {
		return false
	}
	if meta, ok := item["meta"].(map[string]interface{}); ok {
		if types, ok := meta["type"].([]interface{}); ok && len(types) > 0 {
			if name, ok := types[0].(string); ok {
				if _, isV2 := codeToKey[name]; isV2 {
					return true
				}
			}
		}
	}
	for code := range codeToKey {
		if _, ok := item[code]; ok {
			return true
		}
	}
	return false
}

// fillFinancialsFromV2 adds rows for keys that the legacy results left empty.
func fillFinancialsFromV2(stmt *models.FinancialStatement, allDates map[time.Time]bool, v2 []map[string]interface{}, codeToKey map[string]string) {
	for _, item := range v2 {
		for code, key := range codeToKey {
			if _, exists := stmt.Data[key]; exists {
				continue
			}
			points, _ := item[code].([]interface{})
			items := make([]models.FinancialItem, 0, len(points))
			for _, dp := range points {
				fi, ok := parseFinancialV2Item(dp)
				if !ok {
					continue
				}
				items = append(items, fi)
			}
			if len(items) == 0 {
				continue
			}
			sort.Slice(items, func(i, j int) bool { return items[i].AsOfDate.Before(items[j].AsOfDate) })
			for _, fi := range items {
				allDates[fi.AsOfDate] = true
				if stmt.Currency == "" && fi.CurrencyCode != "" {
					stmt.Currency = fi.CurrencyCode
				}
			}
			stmt.Data[key] = items
		}
	}
}

// parseFinancialV2Item parses a dataIdV2 point. Unlike legacy rows, a point
// is kept only when its value object carries a real "raw" number, so a missing
// value never becomes a fake zero.
func parseFinancialV2Item(dp interface{}) (models.FinancialItem, bool) {
	dpMap, ok := dp.(map[string]interface{})
	if !ok {
		return models.FinancialItem{}, false
	}
	date, err := time.Parse("2006-01-02", stringValue(dpMap["asOfDate"]))
	if err != nil {
		return models.FinancialItem{}, false
	}

	// Legacy rows use reportedValue; the codes return restatedValue.
	value, _ := dpMap["reportedValue"].(map[string]interface{})
	if len(value) == 0 {
		value, _ = dpMap["restatedValue"].(map[string]interface{})
	}
	raw, ok := value["raw"].(float64)
	if !ok {
		return models.FinancialItem{}, false
	}
	fmtValue, _ := value["fmt"].(string)
	return models.FinancialItem{
		AsOfDate:     date,
		CurrencyCode: stringValue(dpMap["currencyCode"]),
		PeriodType:   stringValue(dpMap["periodType"]),
		Value:        raw,
		Formatted:    fmtValue,
	}, true
}

func stringValue(v interface{}) string {
	s, _ := v.(string)
	return s
}

func finalizeFinancialsDates(stmt *models.FinancialStatement, allDates map[time.Time]bool) {
	dates := make([]time.Time, 0, len(allDates))
	for d := range allDates {
		dates = append(dates, d)
	}
	sort.Slice(dates, func(i, j int) bool {
		return dates[i].Before(dates[j])
	})
	stmt.Dates = dates
}

func (t *Ticker) parseFinancialsResultDates(result []interface{}, prefix string) (*models.FinancialStatement, map[time.Time]bool) {
	stmt := models.NewFinancialStatement()
	allDates := make(map[time.Time]bool)

	for _, item := range result {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		// Find the data field (it's named with the full key like "annualTotalRevenue")
		for key, value := range itemMap {
			if key == "meta" || key == "timestamp" {
				continue
			}

			// Extract field name by removing prefix
			fieldName := strings.TrimPrefix(key, prefix)
			if fieldName == key {
				continue // Prefix not found, skip
			}

			dataPoints, ok := value.([]interface{})
			if !ok {
				continue
			}

			items := parseFinancialItems(dataPoints, stmt, allDates)

			if len(items) > 0 {
				// Sort items by date ascending
				sort.Slice(items, func(i, j int) bool {
					return items[i].AsOfDate.Before(items[j].AsOfDate)
				})
				stmt.Data[fieldName] = items
			}
		}
	}

	return stmt, allDates
}

func (t *Ticker) financialsChunkedEnabled() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.financialsChunked
}

func (t *Ticker) setFinancialsChunked(enabled bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.financialsChunked = enabled
}

func parseFinancialItems(dataPoints []interface{}, stmt *models.FinancialStatement, allDates map[time.Time]bool) []models.FinancialItem {
	items := make([]models.FinancialItem, 0, len(dataPoints))
	for _, dp := range dataPoints {
		item, ok := parseFinancialItem(dp)
		if !ok {
			continue
		}
		allDates[item.AsOfDate] = true
		if stmt.Currency == "" && item.CurrencyCode != "" {
			stmt.Currency = item.CurrencyCode
		}
		items = append(items, item)
	}
	return items
}

func parseFinancialItem(dp interface{}) (models.FinancialItem, bool) {
	dpMap, ok := dp.(map[string]interface{})
	if !ok {
		return models.FinancialItem{}, false
	}

	asOfDate, _ := dpMap["asOfDate"].(string)
	date, err := time.Parse("2006-01-02", asOfDate)
	if err != nil {
		return models.FinancialItem{}, false
	}

	currencyCode, _ := dpMap["currencyCode"].(string)
	periodType, _ := dpMap["periodType"].(string)
	rawValue, fmtValue := reportedFinancialValue(dpMap)
	return models.FinancialItem{
		AsOfDate:     date,
		CurrencyCode: currencyCode,
		PeriodType:   periodType,
		Value:        rawValue,
		Formatted:    fmtValue,
	}, true
}

func reportedFinancialValue(dpMap map[string]interface{}) (float64, string) {
	reportedValue, _ := dpMap["reportedValue"].(map[string]interface{})
	if reportedValue == nil {
		return 0, ""
	}
	rawValue, _ := reportedValue["raw"].(float64)
	fmtValue, _ := reportedValue["fmt"].(string)
	return rawValue, fmtValue
}

// FinancialsJSON returns raw JSON for debugging.
func (t *Ticker) FinancialsJSON(statementType, freq string) ([]byte, error) {
	stmt, err := t.fetchFinancialsRaw(statementType, freq)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(stmt, "", "  ")
}

// fetchFinancialsRaw fetches raw financials response.
func (t *Ticker) fetchFinancialsRaw(statementType, freq string) (map[string]interface{}, error) {
	var keys []string
	switch statementType {
	case "income":
		keys = endpoints.IncomeStatementKeys
	case "balance-sheet":
		keys = endpoints.BalanceSheetKeys
	case "cash-flow":
		keys = endpoints.CashFlowKeys
	default:
		return nil, fmt.Errorf("invalid statement type: %s", statementType)
	}

	var prefix string
	switch freq {
	case "annual", "":
		prefix = "annual"
	case "quarterly":
		prefix = "quarterly"
	default:
		return nil, fmt.Errorf("invalid frequency: %s", freq)
	}

	typeParams := make([]string, len(keys))
	for i, key := range keys {
		typeParams[i] = prefix + key
	}

	apiURL := fmt.Sprintf("%s/%s", endpoints.FundamentalsURL, t.symbol)

	params := url.Values{}
	params.Set("symbol", t.symbol)
	params.Set("type", strings.Join(typeParams, ","))

	start := time.Date(2016, 12, 31, 0, 0, 0, 0, time.UTC)
	end := time.Now()
	params.Set("period1", fmt.Sprintf("%d", start.Unix()))
	params.Set("period2", fmt.Sprintf("%d", end.Unix()))

	resp, err := t.auth.GetWithCrumb(apiURL, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch financials: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, client.HTTPStatusToError(resp.StatusCode, resp.Body)
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(resp.Body), &result); err != nil {
		return nil, err
	}

	return result, nil
}
