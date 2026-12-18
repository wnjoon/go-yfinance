package ticker

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/wnjoon/go-yfinance/internal/endpoints"
)

func TestFinancialsKeysCoverUpstream(t *testing.T) {
	cases := []struct {
		name     string
		got      []string
		upstream []string
		extra    []string // Go-only keys kept for backward compatibility
	}{
		{"income", endpoints.IncomeStatementKeys, upstreamIncomeKeys, nil},
		{"balance-sheet", endpoints.BalanceSheetKeys, upstreamBalanceSheetKeys, nil},
		{"cash-flow", endpoints.CashFlowKeys, upstreamCashFlowKeys, []string{"OtherInvestingChanges"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.got) != len(tc.upstream)+len(tc.extra) {
				t.Fatalf("got %d keys, want %d upstream + %d Go-only", len(tc.got), len(tc.upstream), len(tc.extra))
			}
			// Upstream order is kept as the prefix; Go-only keys follow.
			for i, want := range tc.upstream {
				if tc.got[i] != want {
					t.Fatalf("key %d = %q, want upstream %q", i, tc.got[i], want)
				}
			}
			for i, want := range tc.extra {
				if got := tc.got[len(tc.upstream)+i]; got != want {
					t.Fatalf("Go-only key %d = %q, want %q", i, got, want)
				}
			}
			seen := map[string]bool{}
			for _, k := range tc.got {
				if seen[k] {
					t.Errorf("duplicate key %q", k)
				}
				seen[k] = true
			}
		})
	}
}

func TestFinancialsKeyCountsMatchUpstream(t *testing.T) {
	if len(upstreamIncomeKeys) != 103 || len(upstreamBalanceSheetKeys) != 149 || len(upstreamCashFlowKeys) != 123 {
		t.Fatalf("unexpected upstream fixture sizes %d/%d/%d", len(upstreamIncomeKeys), len(upstreamBalanceSheetKeys), len(upstreamCashFlowKeys))
	}
}

// TestFinancialsRequestsEveryUpstreamKey checks the whole fetch path: every
// upstream key (plus the income dataIdV2 codes) is requested, both in the
// default single request and in sticky chunked mode.
func TestFinancialsRequestsEveryUpstreamKey(t *testing.T) {
	statements := []struct {
		statement string
		upstream  []string
		v2        int
	}{
		{"income", upstreamIncomeKeys, len(financialsV2FallbackKeys)},
		{"balance-sheet", upstreamBalanceSheetKeys, 0},
		{"cash-flow", upstreamCashFlowKeys, 0},
	}
	for _, st := range statements {
		for _, chunked := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/chunked=%v", st.statement, chunked), func(t *testing.T) {
				tkr, err := New("MSFT")
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				tkr.setFinancialsChunked(chunked)
				var requests []string
				getter := func(_ string, params url.Values) (string, error) {
					requests = append(requests, params.Get("type"))
					return financialsPayloadForTypes(params.Get("type")), nil
				}
				if _, err := tkr.fetchFinancialsWithGetter(st.statement, "annual", getter); err != nil {
					t.Fatalf("fetch: %v", err)
				}
				requested := map[string]bool{}
				for _, r := range requests {
					for _, ty := range strings.Split(r, ",") {
						requested[ty] = true
					}
				}
				for _, key := range st.upstream {
					if !requested["annual"+key] {
						t.Errorf("upstream key %s not requested", key)
					}
				}
				if want := len(st.upstream); len(requested) < want+st.v2 {
					t.Errorf("requested %d types, want at least %d", len(requested), want+st.v2)
				}
				for _, r := range requests {
					if n := len(strings.Split(r, ",")); chunked && n > financialsChunkKeys {
						t.Errorf("chunk with %d types exceeds %d", n, financialsChunkKeys)
					}
				}
			})
		}
	}
}

// TestFinancialsLongRequestStaysSingleFirst documents the chunking decision:
// even when more than financialsChunkKeys types are requested, the single
// request is still tried first and the sticky chunked fallback is kept.
func TestFinancialsLongRequestStaysSingleFirst(t *testing.T) {
	tkr, err := New("MSFT")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	calls := 0
	getter := func(_ string, params url.Values) (string, error) {
		calls++
		return financialsPayloadForTypes(params.Get("type")), nil
	}
	if _, err := tkr.fetchFinancialsWithGetter("balance-sheet", "annual", getter); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if calls != 1 || tkr.financialsChunkedEnabled() {
		t.Fatalf("healthy network: want 1 single request and no chunked flag, got %d calls, chunked=%v", calls, tkr.financialsChunkedEnabled())
	}

	tkr2, _ := New("MSFT")
	calls = 0
	failLong := func(_ string, params url.Values) (string, error) {
		calls++
		if len(strings.Split(params.Get("type"), ",")) > financialsChunkKeys {
			return "", fmt.Errorf("timeout")
		}
		return financialsPayloadForTypes(params.Get("type")), nil
	}
	if _, err := tkr2.fetchFinancialsWithGetter("balance-sheet", "annual", failLong); err != nil {
		t.Fatalf("fallback fetch: %v", err)
	}
	if !tkr2.financialsChunkedEnabled() || calls != 1+3 {
		t.Fatalf("want 1 failed single + 3 chunks and sticky flag, got calls=%d chunked=%v", calls, tkr2.financialsChunkedEnabled())
	}
}
