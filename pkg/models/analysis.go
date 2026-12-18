package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// EPSMethodology selects which EPS methodology Yahoo Finance reports for
// earnings estimates, EPS trend, EPS revisions, and earnings history.
//
// It mirrors the methodology argument of Python yfinance's
// get_earnings_estimate, get_eps_trend, get_eps_revisions, and
// get_earnings_history (added in yfinance 1.8.0).
type EPSMethodology string

const (
	// EPSMethodologyDefault requests Yahoo's default methodology for the
	// ticker (the unsuffixed quoteSummary module). The reported methodology
	// is taken from the module's defaultMethodology field.
	EPSMethodologyDefault EPSMethodology = ""
	// EPSMethodologyGAAP requests GAAP EPS figures.
	EPSMethodologyGAAP EPSMethodology = "gaap"
	// EPSMethodologyNormalized requests Normalized (non-GAAP) EPS figures.
	EPSMethodologyNormalized EPSMethodology = "normalized"
)

// ErrInvalidEPSMethodology is returned when an EPS methodology other than
// "" (default), "gaap", or "normalized" (case-insensitive) is requested.
var ErrInvalidEPSMethodology = errors.New("methodology must be empty (default), 'gaap' or 'normalized'")

// ParseEPSMethodology validates and normalizes an EPS methodology.
//
// Matching is case-insensitive, so "GAAP" and "Normalized" are accepted. An
// empty string returns [EPSMethodologyDefault]. Any other value returns an
// error wrapping [ErrInvalidEPSMethodology].
func ParseEPSMethodology(s string) (EPSMethodology, error) {
	switch m := EPSMethodology(strings.ToLower(s)); m {
	case EPSMethodologyDefault, EPSMethodologyGAAP, EPSMethodologyNormalized:
		return m, nil
	default:
		return "", fmt.Errorf("%w, not %q", ErrInvalidEPSMethodology, s)
	}
}

// RecommendationTrend represents analyst recommendations over time.
type RecommendationTrend struct {
	Trend []Recommendation `json:"trend"`
}

// Recommendation represents analyst recommendation counts for a period.
type Recommendation struct {
	Period     string `json:"period"` // "0m", "-1m", "-2m", "-3m"
	StrongBuy  int    `json:"strongBuy"`
	Buy        int    `json:"buy"`
	Hold       int    `json:"hold"`
	Sell       int    `json:"sell"`
	StrongSell int    `json:"strongSell"`
}

// Total returns total number of recommendations.
func (r *Recommendation) Total() int {
	return r.StrongBuy + r.Buy + r.Hold + r.Sell + r.StrongSell
}

// PriceTarget represents analyst price targets.
type PriceTarget struct {
	Current          float64 `json:"current"`
	High             float64 `json:"high"`
	Low              float64 `json:"low"`
	Mean             float64 `json:"mean"`
	Median           float64 `json:"median"`
	NumberOfAnalysts int     `json:"numberOfAnalysts"`
	// Additional recommendation data
	RecommendationKey  string  `json:"recommendationKey"`  // "buy", "hold", "sell"
	RecommendationMean float64 `json:"recommendationMean"` // 1.0 (strong buy) to 5.0 (strong sell)
}

// EarningsEstimate represents earnings estimates for a period.
type EarningsEstimate struct {
	Period           string  `json:"period"` // "0q", "+1q", "0y", "+1y"
	EndDate          string  `json:"endDate"`
	Currency         string  `json:"currency,omitempty"`
	NumberOfAnalysts int     `json:"numberOfAnalysts"`
	Avg              float64 `json:"avg"`
	Low              float64 `json:"low"`
	High             float64 `json:"high"`
	YearAgoEPS       float64 `json:"yearAgoEps"`
	Growth           float64 `json:"growth"` // as decimal (0.15 = 15%)
	// Methodology is the EPS methodology of the row: the requested one
	// ("gaap" or "normalized"), else Yahoo's defaultMethodology for the
	// ticker ("nongaap" is reported as "normalized"). Empty when unknown.
	Methodology string `json:"methodology,omitempty"`
}

// RevenueEstimate represents revenue estimates for a period.
type RevenueEstimate struct {
	Period           string  `json:"period"`
	EndDate          string  `json:"endDate"`
	Currency         string  `json:"currency,omitempty"`
	NumberOfAnalysts int     `json:"numberOfAnalysts"`
	Avg              float64 `json:"avg"`
	Low              float64 `json:"low"`
	High             float64 `json:"high"`
	YearAgoRevenue   float64 `json:"yearAgoRevenue"`
	Growth           float64 `json:"growth"`
}

// EPSTrend represents EPS trend data for a period.
type EPSTrend struct {
	Period     string  `json:"period"`
	Currency   string  `json:"currency,omitempty"`
	Current    float64 `json:"current"`
	SevenDays  float64 `json:"7daysAgo"`
	ThirtyDays float64 `json:"30daysAgo"`
	SixtyDays  float64 `json:"60daysAgo"`
	NinetyDays float64 `json:"90daysAgo"`
	// Methodology is the EPS methodology of the row; see
	// [EarningsEstimate.Methodology].
	Methodology string `json:"methodology,omitempty"`
}

// EPSRevision represents EPS revision data for a period.
type EPSRevision struct {
	Period         string `json:"period"`
	Currency       string `json:"currency,omitempty"`
	UpLast7Days    int    `json:"upLast7days"`
	UpLast30Days   int    `json:"upLast30days"`
	DownLast7Days  int    `json:"downLast7days"`
	DownLast30Days int    `json:"downLast30days"`
	// Methodology is the EPS methodology of the row; see
	// [EarningsEstimate.Methodology].
	Methodology string `json:"methodology,omitempty"`
}

// EarningsHistory represents historical earnings data.
type EarningsHistory struct {
	History []EarningsHistoryItem `json:"history"`
}

// EarningsHistoryItem represents a single earnings report.
type EarningsHistoryItem struct {
	Period          string    `json:"period"` // "-1q", "-2q", etc.
	Quarter         time.Time `json:"quarter"`
	EPSActual       float64   `json:"epsActual"`
	EPSEstimate     float64   `json:"epsEstimate"`
	EPSDifference   float64   `json:"epsDifference"`
	SurprisePercent float64   `json:"surprisePercent"` // as decimal
	// Methodology is the EPS methodology of the row; see
	// [EarningsEstimate.Methodology].
	Methodology string `json:"methodology,omitempty"`
}

// GrowthEstimate represents growth estimates from various sources.
type GrowthEstimate struct {
	Period         string   `json:"period"`
	StockGrowth    *float64 `json:"stockGrowth,omitempty"` // nil if not available
	IndustryGrowth *float64 `json:"industryGrowth,omitempty"`
	SectorGrowth   *float64 `json:"sectorGrowth,omitempty"`
	IndexGrowth    *float64 `json:"indexGrowth,omitempty"`
}

// AnalysisData holds all analysis data for a ticker.
type AnalysisData struct {
	Recommendations   *RecommendationTrend `json:"recommendations,omitempty"`
	PriceTarget       *PriceTarget         `json:"priceTarget,omitempty"`
	EarningsEstimates []EarningsEstimate   `json:"earningsEstimates,omitempty"`
	RevenueEstimates  []RevenueEstimate    `json:"revenueEstimates,omitempty"`
	EPSTrends         []EPSTrend           `json:"epsTrends,omitempty"`
	EPSRevisions      []EPSRevision        `json:"epsRevisions,omitempty"`
	EarningsHistory   *EarningsHistory     `json:"earningsHistory,omitempty"`
	GrowthEstimates   []GrowthEstimate     `json:"growthEstimates,omitempty"`
}

// TopAnalyst is one row of Yahoo's "Top Analysts" table: a firm's current
// rating on a ticker together with Yahoo's accuracy scores for that firm.
//
// Scores are on a 0-100 scale. Yahoo omits a score or the price target when it
// has none, in which case the pointer is nil.
type TopAnalyst struct {
	// Firm is the analyst firm name (e.g. "Wedbush").
	Firm string `json:"firm"`
	// OverallScore is Yahoo's overall accuracy score for the firm on this
	// ticker (fin_score). Nil when Yahoo has no score.
	OverallScore *float64 `json:"overallScore,omitempty"`
	// DirectionScore is the score for calling the price direction (dir).
	DirectionScore *float64 `json:"directionScore,omitempty"`
	// PriceScore is the score for the accuracy of price targets (pt).
	PriceScore *float64 `json:"priceScore,omitempty"`
	// Rating is the firm's current rating (e.g. "Outperform").
	Rating string `json:"rating"`
	// PriceTarget is the firm's current price target. Nil when none.
	PriceTarget *float64 `json:"priceTarget,omitempty"`
	// Date is the announcement date of the current rating (UTC). The zero
	// time means Yahoo sent no (or an unparsable) date.
	Date time.Time `json:"date"`
}
