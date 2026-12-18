package ticker

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wnjoon/go-yfinance/pkg/client"
)

type fakeRatings struct {
	mu     sync.Mutex
	total  int
	calls  []url.Values
	urls   []string
	status int
	// emptyAfter, if >0, serves empty pages once offset >= emptyAfter.
	emptyAfter int
}

func (f *fakeRatings) get(rawURL string, params url.Values) (*client.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, params)
	f.urls = append(f.urls, rawURL)
	if f.status != 0 {
		return &client.Response{StatusCode: f.status, Body: "nope"}, nil
	}
	var offset, limit int
	offset, _ = strconv.Atoi(params.Get("offset"))
	limit, _ = strconv.Atoi(params.Get("limit"))
	n := limit
	if offset+n > f.total {
		n = f.total - offset
	}
	if f.emptyAfter > 0 && offset >= f.emptyAfter {
		n = 0
	}
	if n < 0 {
		n = 0
	}
	items := make([]string, n)
	for i := range items {
		items[i] = fmt.Sprintf(`{"analyst":"Firm%d","fin_score":{"raw":%d.5,"fmt":"x"},"dir":{"raw":70.5},"pt":{"raw":95.1},"rating_current":"Buy","pt_current":%d.0,"announcement_date":"2026-11-18"}`, offset+i, 1000-offset-i, offset+i)
	}
	body := fmt.Sprintf(`{"items":[%s],"total":%d}`, strings.Join(items, ","), f.total)
	return &client.Response{StatusCode: 200, Body: body}, nil
}

func newRatingsTicker(t *testing.T, f *fakeRatings) *Ticker {
	t.Helper()
	tkr, err := New("amzn")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tkr.Close)
	tkr.ratingsGetter = f.get
	return tkr
}

func TestTopAnalystsPagesPast100(t *testing.T) {
	f := &fakeRatings{total: 250}
	tkr := newRatingsTicker(t, f)

	got, err := tkr.TopAnalysts()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 250 {
		t.Fatalf("len = %d, want 250", len(got))
	}
	if len(f.calls) != 3 {
		t.Fatalf("requests = %d, want 3", len(f.calls))
	}
	for i, wantOffset := range []string{"0", "100", "200"} {
		p := f.calls[i]
		want := map[string]string{
			"symbol": "AMZN", "limit": "100", "offset": wantOffset,
			"order_by": "fin_score", "desc": "true", "exclude_noncurrent": "true",
		}
		if len(p) != len(want) {
			t.Fatalf("params = %v, want exactly %v", p, want)
		}
		for k, v := range want {
			if p.Get(k) != v {
				t.Fatalf("call %d param %s = %q, want %q", i, k, p.Get(k), v)
			}
		}
		if f.urls[i] != "https://query1.finance.yahoo.com/v2/ratings/" {
			t.Fatalf("url = %q", f.urls[i])
		}
	}
	if got[0].Firm != "Firm0" || got[249].Firm != "Firm249" {
		t.Fatalf("order not preserved: %s ... %s", got[0].Firm, got[249].Firm)
	}
	a := got[1]
	if a.OverallScore == nil || *a.OverallScore != 999.5 || *a.DirectionScore != 70.5 ||
		*a.PriceScore != 95.1 || *a.PriceTarget != 1.0 || a.Rating != "Buy" {
		t.Fatalf("bad parse: %+v", a)
	}
	if !a.Date.Equal(time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("date = %v", a.Date)
	}
}

func TestTopAnalystsStopsOnTotalAndCaches(t *testing.T) {
	f := &fakeRatings{total: 100}
	tkr := newRatingsTicker(t, f)
	got, err := tkr.TopAnalysts()
	if err != nil || len(got) != 100 {
		t.Fatalf("got %d, err %v", len(got), err)
	}
	if len(f.calls) != 1 {
		t.Fatalf("requests = %d, want 1", len(f.calls))
	}
	// Cached; mutation of the returned slice must not leak.
	got[0].Firm = "mutated"
	*got[0].OverallScore = -1
	again, _ := tkr.TopAnalysts()
	if len(f.calls) != 1 || again[0].Firm != "Firm0" || *again[0].OverallScore != 1000.5 {
		t.Fatalf("cache not used or mutated: calls=%d %+v", len(f.calls), again[0])
	}
	tkr.ClearCache()
	if _, err := tkr.TopAnalysts(); err != nil || len(f.calls) != 2 {
		t.Fatalf("ClearCache did not refetch: calls=%d err=%v", len(f.calls), err)
	}
}

func TestTopAnalystsStopsOnEmptyPage(t *testing.T) {
	// total claims 500 but Yahoo runs dry after 100.
	f := &fakeRatings{total: 500, emptyAfter: 100}
	tkr := newRatingsTicker(t, f)
	got, err := tkr.TopAnalysts()
	if err != nil || len(got) != 100 {
		t.Fatalf("got %d, err %v", len(got), err)
	}
	if len(f.calls) != 2 {
		t.Fatalf("requests = %d, want 2", len(f.calls))
	}
}

func TestTopAnalystsEmptyAndNullable(t *testing.T) {
	f := &fakeRatings{total: 0}
	tkr := newRatingsTicker(t, f)
	got, err := tkr.TopAnalysts()
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %#v, err %v; want empty non-nil", got, err)
	}

	tkr2, _ := New("AMZN")
	defer tkr2.Close()
	tkr2.ratingsGetter = func(string, url.Values) (*client.Response, error) {
		return &client.Response{StatusCode: 200, Body: `{"items":[
			{"analyst":"A","fin_score":null,"dir":{},"rating_current":"Hold","pt_current":null,"announcement_date":"bad"},
			{"analyst":"B","fin_score":{"raw":1.5},"pt":{"raw":2},"rating_current":"Buy","pt_current":3,"announcement_date":"2026-10-30"}],"total":2}`}, nil
	}
	rows, err := tkr2.TopAnalysts()
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	a := rows[0]
	if a.OverallScore != nil || a.DirectionScore != nil || a.PriceScore != nil || a.PriceTarget != nil || !a.Date.IsZero() {
		t.Fatalf("nullable fields not nil: %+v", a)
	}
	b := rows[1]
	if *b.OverallScore != 1.5 || b.DirectionScore != nil || *b.PriceScore != 2 || *b.PriceTarget != 3 {
		t.Fatalf("bad row B: %+v", b)
	}
}

func TestTopAnalystsHTTPErrorNotCached(t *testing.T) {
	f := &fakeRatings{total: 1, status: 500}
	tkr := newRatingsTicker(t, f)
	if _, err := tkr.TopAnalysts(); err == nil {
		t.Fatal("want error")
	}
	f.status = 429
	if _, err := tkr.TopAnalysts(); err == nil {
		t.Fatal("want rate limit error")
	}
	f.status = 0
	if rows, err := tkr.TopAnalysts(); err != nil || len(rows) != 1 {
		t.Fatalf("recovery failed: %v %v", rows, err)
	}
}

func TestTopAnalystsConcurrent(t *testing.T) {
	f := &fakeRatings{total: 150}
	tkr := newRatingsTicker(t, f)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rows, err := tkr.TopAnalysts(); err != nil || len(rows) != 150 {
				t.Errorf("rows=%d err=%v", len(rows), err)
			}
		}()
	}
	wg.Wait()
}
