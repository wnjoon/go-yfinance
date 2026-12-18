package models

// YearlyEarnings is one fiscal-year row of the Yahoo "earnings" module
// (earnings.financialsChart.yearly).
//
// Monetary values are in Earnings.FinancialCurrency. A nil pointer means
// Yahoo did not report the value.
type YearlyEarnings struct {
	// Year is the fiscal year (the "Year" label), e.g. 2025.
	Year int `json:"year"`

	// Revenue is the total revenue for the year.
	Revenue *float64 `json:"revenue,omitempty"`

	// Earnings is the net earnings for the year.
	Earnings *float64 `json:"earnings,omitempty"`

	// ProfitMargin is Earnings divided by Revenue, when reported.
	ProfitMargin *float64 `json:"profitMargin,omitempty"`
}

// QuarterlyEarnings is one quarterly row of the Yahoo "earnings" module
// (earnings.financialsChart.quarterly).
type QuarterlyEarnings struct {
	// Quarter is the calendar quarter label (the "Quarter" label), e.g. "4Q2025".
	Quarter string `json:"quarter"`

	// FiscalQuarter is the company's fiscal quarter label, e.g. "1Q2026".
	// Empty when Yahoo does not provide it.
	FiscalQuarter string `json:"fiscalQuarter,omitempty"`

	// Revenue is the total revenue for the quarter.
	Revenue *float64 `json:"revenue,omitempty"`

	// Earnings is the net earnings for the quarter.
	Earnings *float64 `json:"earnings,omitempty"`

	// ProfitMargin is Earnings divided by Revenue, when reported.
	ProfitMargin *float64 `json:"profitMargin,omitempty"`
}

// Earnings holds the yearly and quarterly revenue/earnings history from the
// Yahoo "earnings" quoteSummary module.
//
// Example:
//
//	e, err := ticker.Earnings()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, y := range e.Yearly {
//	    if y.Revenue != nil {
//	        fmt.Printf("%d revenue: %.0f %s\n", y.Year, *y.Revenue, e.FinancialCurrency)
//	    }
//	}
type Earnings struct {
	// FinancialCurrency is the currency of the reported figures
	// (defaults to "USD" when Yahoo omits it).
	FinancialCurrency string `json:"financialCurrency"`

	// Yearly contains the yearly rows in Yahoo's order (oldest first).
	Yearly []YearlyEarnings `json:"yearly"`

	// Quarterly contains the quarterly rows in Yahoo's order (oldest first).
	Quarterly []QuarterlyEarnings `json:"quarterly"`
}
