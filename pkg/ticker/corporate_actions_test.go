package ticker

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func caBody(rows string) string {
	return quoteSummaryBody("corporateActions", `{"corporateActions":[`+rows+`],"maxAge":1}`)
}

func caRow(epochMs, eventType, meta, msg string) string {
	return `{"header":"x","message":"` + msg + `","meta":{"eventType":"` + eventType + `","dateEpochMs":` + epochMs + meta + `}}`
}

// Mirrors upstream test_dates_and_amounts.
func TestCorporateActionsDatesAndAmounts(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("corporateActions", 200, caBody(strings.Join([]string{
		caRow("1796101200000", "DIVIDEND", `,"amount":"0.53"`, "KO dividend"), // 2026-12-01 00:00 New York
		caRow("1796050800000", "DIVIDEND", `,"amount":"45"`, ""),              // 2026-12-01 00:00 Tokyo
		caRow("1796101200000", "SPLIT", `,"splitRatio":"1:20"`, "KO split"),
	}, ",")))
	tkr := newFakeAnalysisTicker(t, fake)

	got, err := tkr.CorporateActions()
	if err != nil {
		t.Fatalf("CorporateActions: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d", len(got))
	}
	want := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for i, a := range got {
		if !a.Date.Equal(want) || a.Date.Location() != time.UTC {
			t.Errorf("row %d date = %v, want %v", i, a.Date, want)
		}
	}
	assertFloat(t, "amount0", *got[0].Amount, 0.53)
	assertFloat(t, "amount1", *got[1].Amount, 45)
	if got[0].Type != "DIVIDEND" || got[0].Description != "KO dividend" || got[0].Ratio != "" {
		t.Errorf("dividend row = %+v", got[0])
	}
	if got[2].Type != "SPLIT" || got[2].Ratio != "1:20" || got[2].Amount != nil {
		t.Errorf("split row = %+v", got[2])
	}

	// Cached, and the returned slice is a copy.
	*got[0].Amount = -1
	again, err := tkr.CorporateActions()
	if err != nil {
		t.Fatal(err)
	}
	assertFloat(t, "cached amount", *again[0].Amount, 0.53)
	if n := fake.count("corporateActions"); n != 1 {
		t.Errorf("requests = %d, want 1", n)
	}
	tkr.ClearCache()
	if _, err := tkr.CorporateActions(); err != nil {
		t.Fatal(err)
	}
	if n := fake.count("corporateActions"); n != 2 {
		t.Errorf("requests after ClearCache = %d, want 2", n)
	}
}

func TestCorporateActionsAmountLenient(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("corporateActions", 200, caBody(strings.Join([]string{
		caRow("1796101200000", "DIVIDEND", `,"amount":1.25`, ""),
		caRow("1796101200000", "DIVIDEND", `,"amount":"n/a"`, ""),
		caRow("1796101200000", "DIVIDEND", `,"amount":null`, ""),
		caRow("1796101200000", "DIVIDEND", ``, ""),
	}, ",")))
	got, err := newFakeAnalysisTicker(t, fake).CorporateActions()
	if err != nil {
		t.Fatal(err)
	}
	assertFloat(t, "numeric amount", *got[0].Amount, 1.25)
	for i := 1; i < 4; i++ {
		if got[i].Amount != nil {
			t.Errorf("row %d amount = %v, want nil", i, *got[i].Amount)
		}
	}
}

func TestRoundToUTCDay(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		ms   int64
		want time.Time
	}{
		{"exact midnight", day.UnixMilli(), day},
		{"21:00 UTC rounds up", day.Add(-3 * time.Hour).UnixMilli(), day},
		{"03:00 UTC rounds down", day.Add(3 * time.Hour).UnixMilli(), day},
		{"just before noon rounds down", day.Add(12*time.Hour - time.Millisecond).UnixMilli(), day},
		{"just after noon rounds up", day.Add(12*time.Hour + time.Millisecond).UnixMilli(), day.AddDate(0, 0, 1)},
		{"tie goes to even day number (stays)", day.Add(12 * time.Hour).UnixMilli(), day},
		{"tie goes to even day number (up)", day.AddDate(0, 0, 1).Add(12 * time.Hour).UnixMilli(), day.AddDate(0, 0, 2)},
		{"pre-1970", time.Date(1969, 12, 31, 21, 0, 0, 0, time.UTC).UnixMilli(), time.Unix(0, 0).UTC()},
	}
	for _, c := range cases {
		if got := roundToUTCDay(c.ms); !got.Equal(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCorporateActionsEmpty(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("corporateActions", 200, caBody(""))
	got, err := newFakeAnalysisTicker(t, fake).CorporateActions()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("want empty non-nil slice, got %#v", got)
	}
}

func TestCorporateActionsMalformed(t *testing.T) {
	bodies := map[string]string{
		"module missing":     `{"quoteSummary":{"result":[{}],"error":null}}`,
		"list missing":       quoteSummaryBody("corporateActions", `{"maxAge":1}`),
		"list wrong type":    quoteSummaryBody("corporateActions", `{"corporateActions":{}}`),
		"module null":        quoteSummaryBody("corporateActions", `null`),
		"row not object":     caBody(`"junk"`),
		"row without meta":   caBody(`{"message":"x"}`),
		"row without date":   caBody(`{"meta":{"eventType":"DIVIDEND"}}`),
		"row date not valid": caBody(`{"meta":{"dateEpochMs":"soon"}}`),
		"not json":           `nope`,
		"no result":          `{"quoteSummary":{"result":[],"error":null}}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			fake := newFakeQuoteSummary()
			fake.set("corporateActions", 200, body)
			got, err := newFakeAnalysisTicker(t, fake).CorporateActions()
			if err == nil || got != nil {
				t.Fatalf("want error, got %v, %v", got, err)
			}
		})
	}
}

func TestCorporateActionsHTTPError(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("corporateActions", 500, `{}`)
	if _, err := newFakeAnalysisTicker(t, fake).CorporateActions(); err == nil {
		t.Fatal("want error")
	}
}

func TestCorporateActionsConcurrent(t *testing.T) {
	fake := newFakeQuoteSummary()
	fake.set("corporateActions", 200, caBody(caRow("1796101200000", "SPLIT", `,"splitRatio":"2:1"`, "")))
	tkr := newFakeAnalysisTicker(t, fake)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%5 == 0 {
				tkr.ClearCache()
			}
			got, err := tkr.CorporateActions()
			if err != nil || len(got) != 1 {
				t.Errorf("CorporateActions: %v %v", got, err)
			}
		}(i)
	}
	wg.Wait()
}
