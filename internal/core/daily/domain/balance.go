package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	AvailableBalance = "available_balance"
	AvailableSavings = "available_savings"
	Holdfunds        = "hold_funds"
)

type Balance struct {
	Date      time.Time
	AccountID int64
	OrgID     string
	Balances  map[string]decimal.Decimal
	Version   int64
}

// Day normalizes t to the calendar day used by daily_balances, at midnight UTC.
// It keeps the wall-clock date components (without timezone conversion) to stay
// consistent with the date persisted from the event timestamp.
func Day(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
