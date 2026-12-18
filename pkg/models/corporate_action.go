package models

import "time"

// CorporateAction is one dividend, split or other corporate event reported by
// the Yahoo "corporateActions" quoteSummary module.
//
// Example:
//
//	actions, err := ticker.CorporateActions()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, a := range actions {
//	    fmt.Printf("%s %s %s\n", a.Date.Format("2006-01-02"), a.Type, a.Description)
//	}
type CorporateAction struct {
	// Date is the event date at midnight UTC. Yahoo sends midnight in the
	// exchange timezone; it is rounded to the nearest UTC day.
	Date time.Time `json:"date"`

	// Type is Yahoo's event type, e.g. "DIVIDEND" or "SPLIT".
	Type string `json:"type"`

	// Amount is the event amount (e.g. dividend per share). Nil when absent
	// or not numeric.
	Amount *float64 `json:"amount,omitempty"`

	// Ratio is the split ratio such as "1:20" (splits only).
	Ratio string `json:"ratio,omitempty"`

	// Description is Yahoo's human-readable message for the event.
	Description string `json:"description,omitempty"`
}
