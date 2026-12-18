# go-yfinance v1.9.0

**Python yfinance v1.9.0 Parity Release**

This release ports the Python yfinance `1.8.0...1.9.0` behavior range onto
go-yfinance v1.8.0, and fixes several Go-side issues found while auditing it.
Every upstream commit has a recorded disposition in the
[v1.9.0 progress document](https://wnjoon.github.io/go-yfinance/development/v1.9.0-progress/).

## Changes

### Financials

- Yahoo now returns some income statement rows empty under their legacy names.
  `IncomeStatement` fills `TotalRevenue`, `DilutedEPS`, `BasicEPS`,
  `DilutedAverageShares`, `BasicAverageShares` and `DividendPerShare` from
  Yahoo's dataIdV2 codes when the legacy row is missing. The codes are
  requested in the same request; legacy data always wins, and a code value
  without a real `raw` number is ignored.
- The statement key lists now match upstream `fundamentals_keys` (income 103,
  balance sheet 149, cash flow 123 keys; Go also keeps `OtherInvestingChanges`).
  Many rows that Python returned and Go never requested are now available.
- `DividendPerShare` is requested for the income statement.
- `trailing` statements have their own cache slot. Before, a `trailing` call
  overwrote the cached `quarterly` statement.

### New Ticker methods

- `Ticker.Earnings()`: yearly and quarterly revenue / earnings / profit margin
  from the quoteSummary `earnings` module, with the financial currency.
- `Ticker.CorporateActions()`: announced corporate actions (for example an
  upcoming dividend or split): date, type, amount, split ratio, description.
- `Ticker.TopAnalysts()`: Yahoo's "Top Analysts" table (firm, overall /
  direction / price scores, rating, price target, date), all pages, best
  overall score first. Scores and price target are nil when Yahoo omits them.

### Calendar and holders

- `Calendar()` dividend, ex-dividend and earnings dates are now UTC. They were
  local time, so formatting them as dates could be a day off depending on the
  machine's time zone.
- New `Calendar.IsEarningsDateEstimate` (nil when Yahoo omits it).
- New `InsiderHolder.PositionIndirectDate`.
- The other date-only holder fields (`InsiderHolder.LatestTransDate`,
  `PositionDirectDate`, `Holder.DateReported`, `InsiderTransaction.StartDate`)
  are UTC as well.

### Options

- `OptionChain(date)` refetches the expirations once when the date is missing
  from a cache that existed before the call (Yahoo's list can be stale). A
  list fetched during the same call is not fetched again.
- Expiration keys, `Options()` and `OptionChain.Expiration` use UTC. West of
  UTC every key used to be the previous day, so valid dates could be reported
  as not found.
- `Options()` is sorted ascending, also on a cache hit.
- The options cache is now safe for concurrent use.

### Live WebSocket

- `Listen` keeps reconnecting after the connection drops. A failed redial is
  reported to the error handler and retried every reconnect delay until
  `Close()`; before, one failed redial stopped `Listen`.
- `Close()` is documented as terminal: create a new client with `live.New()`
  to stream again.

### Market and MIC codes

- `MarketTimezone.GMTOffset` is filled. Yahoo sends it as a string, which was
  ignored, so it was always 0. It is in seconds (the doc comment said
  milliseconds).
- New MIC `CHIA` (Cboe Australia, Yahoo suffix `XA`); `XAUS` stays as a
  legacy alias. The suffix-to-MIC map is now deterministic.

## Behavior changes to review when upgrading

- `utils.GetMIC("XA")` returns `CHIA` instead of `XAUS`.
- `MarketTimezone.GMTOffset` is the real offset in seconds instead of 0.
- Calendar, holder and option `time.Time` values are in UTC instead of the
  local time zone (same instants; dates formatted from them can change).
- `Options()` returns expirations in ascending order.
- `IncomeStatement` / `BalanceSheet` / `CashFlow` return more rows.
- `Listen` no longer returns when a reconnect fails.

## Adapted or not applicable

- Python deprecates `Ticker.fast_info`; Go keeps `FastInfo()` without a
  deprecation, because it has none of the Python implementation's issues.
- Python lets a closed WebSocket be reused; Go's `Close()` stays terminal.
- Options: Python refetches `config.network.retries` times (default 0); Go
  refetches once, and only from an existing cache.
- Financials: Go keeps trying the single long request first and falls back to
  chunked requests, as Python 1.9.0 does.
- Python-only and pandas-only changes (cookie / timezone caches, pickle to
  JSON, 30m resampling, multi-day repair through 1d resampling, `stacklevel`,
  numpy inputs, repair dependencies, `sustainability`) are not applicable; see
  the progress document.

## Known remaining gaps

`get_earnings_dates`, dividend currency conversion and reconstruction from
finer intervals are still not ported. Details, including the gaps carried over
from v1.8.0, are in the progress document.

## Installation

```bash
go get github.com/wnjoon/go-yfinance@v1.9.0
```

## Documentation

- [API Reference](https://wnjoon.github.io/go-yfinance/API/)
- [MIC Codes](https://wnjoon.github.io/go-yfinance/advanced/mic-codes/)
- [v1.9.0 Progress](https://wnjoon.github.io/go-yfinance/development/v1.9.0-progress/)
