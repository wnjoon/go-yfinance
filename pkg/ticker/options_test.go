package ticker

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wnjoon/go-yfinance/pkg/models"
)

func TestOptionsModels(t *testing.T) {
	// Test optionsCache struct
	cache := &optionsCache{
		expirations: make(map[string]int64),
		strikes:     []float64{100.0, 105.0, 110.0},
	}

	cache.expirations["2024-01-19"] = 1705622400
	cache.expirations["2024-02-16"] = 1708041600

	if len(cache.expirations) != 2 {
		t.Errorf("Expected 2 expirations, got %d", len(cache.expirations))
	}

	if len(cache.strikes) != 3 {
		t.Errorf("Expected 3 strikes, got %d", len(cache.strikes))
	}
}

func TestTickerWithOptionsCache(t *testing.T) {
	// Test that Ticker properly initializes with nil optionsCache
	tkr, err := New("AAPL")
	if err != nil {
		t.Fatalf("Failed to create ticker: %v", err)
	}
	defer tkr.Close()

	if tkr.optionsCache != nil {
		t.Error("Expected optionsCache to be nil initially")
	}
}

func TestClearCacheIncludesOptions(t *testing.T) {
	tkr, err := New("AAPL")
	if err != nil {
		t.Fatalf("Failed to create ticker: %v", err)
	}
	defer tkr.Close()

	// Manually set optionsCache
	tkr.optionsCache = &optionsCache{
		expirations: map[string]int64{"2024-01-19": 1705622400},
		strikes:     []float64{100.0},
	}

	// Clear cache
	tkr.ClearCache()

	if tkr.optionsCache != nil {
		t.Error("Expected optionsCache to be nil after ClearCache")
	}
}

func TestOptionModelHelpers(t *testing.T) {
	// Import models package for this test
	// Test time conversion helpers

	// Unix timestamp for 2024-01-19 00:00:00 UTC
	timestamp := int64(1705622400)
	expected := time.Unix(timestamp, 0)

	if expected.Year() != 2024 {
		t.Errorf("Expected year 2024, got %d", expected.Year())
	}

	if expected.Month() != time.January {
		t.Errorf("Expected January, got %v", expected.Month())
	}
}

// Integration test - commented out for CI, run manually
// func TestOptionsLive(t *testing.T) {
// 	tkr, err := New("AAPL")
// 	if err != nil {
// 		t.Fatalf("Failed to create ticker: %v", err)
// 	}
// 	defer tkr.Close()
//
// 	// Test Options() - get expiration dates
// 	expirations, err := tkr.Options()
// 	if err != nil {
// 		t.Fatalf("Failed to get options: %v", err)
// 	}
//
// 	if len(expirations) == 0 {
// 		t.Error("Expected at least one expiration date")
// 	}
//
// 	t.Logf("Found %d expiration dates", len(expirations))
// 	for i, exp := range expirations[:min(5, len(expirations))] {
// 		t.Logf("  %d: %s", i+1, exp.Format("2006-01-02"))
// 	}
//
// 	// Test OptionChain() - get nearest expiration
// 	chain, err := tkr.OptionChain("")
// 	if err != nil {
// 		t.Fatalf("Failed to get option chain: %v", err)
// 	}
//
// 	if chain == nil {
// 		t.Fatal("Expected non-nil option chain")
// 	}
//
// 	t.Logf("Calls: %d, Puts: %d", len(chain.Calls), len(chain.Puts))
//
// 	if len(chain.Calls) > 0 {
// 		call := chain.Calls[0]
// 		t.Logf("First call: Strike=%.2f, Bid=%.2f, Ask=%.2f, IV=%.4f",
// 			call.Strike, call.Bid, call.Ask, call.ImpliedVolatility)
// 	}
//
// 	// Test Strikes()
// 	strikes, err := tkr.Strikes()
// 	if err != nil {
// 		t.Fatalf("Failed to get strikes: %v", err)
// 	}
//
// 	t.Logf("Found %d strike prices", len(strikes))
// }

// Midnight UTC timestamps: 2025-01-17, 2025-01-24, 2025-02-21.
const (
	expJan17 = int64(1737072000)
	expJan24 = int64(1737676800)
	expFeb21 = int64(1740096000)
)

func optionsResponse(t *testing.T, expirations []int64, chainExp int64) *models.OptionChainResponse {
	t.Helper()
	body := map[string]interface{}{"optionChain": map[string]interface{}{"result": []interface{}{map[string]interface{}{
		"expirationDates": expirations,
		"strikes":         []float64{100, 110},
		"options":         []interface{}{map[string]interface{}{"expirationDate": chainExp, "calls": []interface{}{}, "puts": []interface{}{}}},
	}}}}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var resp models.OptionChainResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatal(err)
	}
	return &resp
}

type optionsStub struct {
	mu        sync.Mutex
	expiries  [][]int64 // successive expiration lists for "" requests (last one repeats)
	listCalls int
	dateCalls []string
}

func (s *optionsStub) fetch(t *testing.T) func(string) (*models.OptionChainResponse, error) {
	return func(date string) (*models.OptionChainResponse, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if date != "" {
			s.dateCalls = append(s.dateCalls, date)
			var ts int64
			_, _ = fmt.Sscan(date, &ts)
			return optionsResponse(t, nil, ts), nil
		}
		i := s.listCalls
		if i >= len(s.expiries) {
			i = len(s.expiries) - 1
		}
		s.listCalls++
		return optionsResponse(t, s.expiries[i], s.expiries[i][0]), nil
	}
}

func newStubTicker(t *testing.T, stub *optionsStub) *Ticker {
	t.Helper()
	return &Ticker{symbol: "TEST", optionsFetcher: stub.fetch(t)}
}

func TestOptionChainStaleCacheRefetchesOnce(t *testing.T) {
	stub := &optionsStub{expiries: [][]int64{{expJan17}, {expJan17, expJan24}}}
	tkr := newStubTicker(t, stub)
	if _, err := tkr.Options(); err != nil {
		t.Fatal(err)
	}
	chain, err := tkr.OptionChain("2025-01-24")
	if err != nil {
		t.Fatal(err)
	}
	if stub.listCalls != 2 {
		t.Errorf("expiration requests = %d, want 2 (initial + one refetch)", stub.listCalls)
	}
	if len(stub.dateCalls) != 1 || stub.dateCalls[0] != fmt.Sprint(expJan24) {
		t.Errorf("dated requests = %v", stub.dateCalls)
	}
	if chain.Expiration.Unix() != expJan24 || chain.Expiration.Location() != time.UTC {
		t.Errorf("Expiration = %v", chain.Expiration)
	}
	// Refetch replaced the cache cleanly: new key present, still sorted.
	got, _ := tkr.Options()
	if len(got) != 2 || !got[0].Before(got[1]) {
		t.Errorf("Options = %v", got)
	}
}

func TestOptionChainFreshFetchMissingDateNoRefetch(t *testing.T) {
	stub := &optionsStub{expiries: [][]int64{{expJan24, expJan17}}}
	tkr := newStubTicker(t, stub)
	_, err := tkr.OptionChain("2030-01-01")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("err = %v", err)
	}
	if stub.listCalls != 1 || len(stub.dateCalls) != 0 {
		t.Errorf("requests: list=%d dated=%v, want exactly 1 list request", stub.listCalls, stub.dateCalls)
	}
	if !strings.Contains(err.Error(), "[2025-01-17 2025-01-24]") {
		t.Errorf("available dates not sorted ascending: %v", err)
	}
}

func TestOptionChainStillMissingAfterRefetch(t *testing.T) {
	stub := &optionsStub{expiries: [][]int64{{expJan17}}}
	tkr := newStubTicker(t, stub)
	if _, err := tkr.Options(); err != nil {
		t.Fatal(err)
	}
	_, err := tkr.OptionChain("2030-01-01")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("err = %v", err)
	}
	if stub.listCalls != 2 {
		t.Errorf("expiration requests = %d, want 2 (initial + exactly one refetch)", stub.listCalls)
	}
}

func TestOptionChainRefetchReplacesStaleKeys(t *testing.T) {
	stub := &optionsStub{expiries: [][]int64{{expJan17, expJan24}, {expJan24, expFeb21}}}
	tkr := newStubTicker(t, stub)
	if _, err := tkr.Options(); err != nil {
		t.Fatal(err)
	}
	if _, err := tkr.OptionChain("2025-02-21"); err != nil {
		t.Fatal(err)
	}
	c := tkr.loadOptionsCache()
	if _, stale := c.expirations["2025-01-17"]; stale || len(c.expirations) != 2 {
		t.Errorf("stale key left in cache: %v", c.expirations)
	}
}

func TestOptionsSortedAndUTCAcrossTimeZones(t *testing.T) {
	for _, tz := range []string{"America/Los_Angeles", "Asia/Seoul", "UTC"} {
		t.Run(tz, func(t *testing.T) {
			setOptionsTestLocalTZ(t, tz)
			stub := &optionsStub{expiries: [][]int64{{expFeb21, expJan17, expJan24}}}
			tkr := newStubTicker(t, stub)
			want := []string{"2025-01-17", "2025-01-24", "2025-02-21"}
			for pass, name := range []string{"fresh fetch", "cache hit"} {
				got, err := tkr.Options()
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != 3 {
					t.Fatalf("%s: len = %d", name, len(got))
				}
				for i, d := range got {
					if d.Format("2006-01-02") != want[i] || d.Location() != time.UTC {
						t.Errorf("%s: [%d] = %v, want %s UTC", name, i, d, want[i])
					}
				}
				if pass == 1 && stub.listCalls != 1 {
					t.Errorf("cache hit issued extra requests: %d", stub.listCalls)
				}
			}
			c := tkr.loadOptionsCache()
			for _, k := range want {
				if _, ok := c.expirations[k]; !ok {
					t.Errorf("missing key %s in %v", k, c.expirations)
				}
			}
			chain, err := tkr.OptionChain("2025-01-24")
			if err != nil {
				t.Fatal(err)
			}
			if chain.Expiration.Format("2006-01-02") != "2025-01-24" {
				t.Errorf("chain expiration = %v", chain.Expiration)
			}
		})
	}
}

func TestOptionChainConcurrentAccess(t *testing.T) {
	stub := &optionsStub{expiries: [][]int64{{expJan17, expJan24}}}
	tkr := newStubTicker(t, stub)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			switch i % 4 {
			case 0:
				_, _ = tkr.Options()
			case 1:
				_, _ = tkr.OptionChain("2025-01-24")
			case 2:
				_, _ = tkr.OptionChain("2099-01-01")
			default:
				_, _ = tkr.Strikes()
				tkr.ClearCache()
			}
		}(i)
	}
	wg.Wait()
}

func setOptionsTestLocalTZ(t *testing.T, name string) {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Skipf("tz %s unavailable: %v", name, err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })
}
