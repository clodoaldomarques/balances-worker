package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	MaxLimit       = "max_limit"
	TotalLimit     = "total_limit"
	OverdraftLimit = "overdraft_limit"
)

const (
	Available = "available"
	Savings   = "savings"
	Blocked   = "blocked"
)

type Type string

// Event is the envelope consumed from SQS, equivalent to the contract emitted by balances-api.
type Event struct {
	EventID   uuid.UUID `json:"event_id"`
	EventType string    `json:"event_type"`
	Data      any       `json:"event_data"`
	EventDate time.Time `json:"event_date"`
}

var (
	CREATE_ACCOUNT Type = "create_account"
	UPDATE_ACCOUNT Type = "update_account"
	PROCESS_ENTRY  Type = "process_entry"
	layout              = "2006-01-02"
)

type CreateAccountEvent struct {
	AccountID string                     `json:"account_id"`
	OrgID     string                     `json:"org_id"`
	ProgramID int64                      `json:"program_id"`
	Limits    map[string]decimal.Decimal `json:"limits"`
	Balances  map[string]decimal.Decimal `json:"balances"`
	CreatedAt time.Time                  `json:"created_at"`
	Status    string                     `json:"status"`
	Version   int64                      `json:"version"`
}

func (cae CreateAccountEvent) ToDailyBalance() Balance {
	return Balance{
		Date:      parseBalanceDate(cae.CreatedAt.Format(layout)),
		AccountID: cae.AccountID,
		OrgID:     cae.OrgID,
		Balances:  calculate(cae.Limits, cae.Balances),
		Version:   cae.Version,
	}
}

type UpdateAccountEvent struct {
	AccountID string                     `json:"account_id"`
	OrgID     string                     `json:"org_id"`
	ProgramID int64                      `json:"program_id"`
	Limits    map[string]decimal.Decimal `json:"limits"`
	Balances  map[string]decimal.Decimal `json:"balances"`
	Status    string                     `json:"status"`
	UpdatedAt time.Time                  `json:"updated_at"`
	Version   int64                      `json:"version"`
}

func (uae UpdateAccountEvent) ToDailyBalance() Balance {
	return Balance{
		Date:      parseBalanceDate(uae.UpdatedAt.Format(layout)),
		AccountID: uae.AccountID,
		OrgID:     uae.OrgID,
		Balances:  calculate(uae.Limits, uae.Balances),
		Version:   uae.Version,
	}
}

type ProcessEntryEvent struct {
	AccountID      string                     `json:"account_id"`
	OrgID          string                     `json:"org_id"`
	CorrelationID  string                     `json:"correlation_id"`
	ProcessingCode string                     `json:"processing_code"`
	ProgramID      int64                      `json:"program_id"`
	Impacts        []ImpactEvent              `json:"impacts"`
	Limits         map[string]decimal.Decimal `json:"limits"`
	Balances       map[string]decimal.Decimal `json:"balances"`
	Version        int64                      `json:"version"`
	CreatedAt      time.Time                  `json:"created_at"`
}

func (pee ProcessEntryEvent) ToDailyBalance() Balance {
	return Balance{
		Date:      parseBalanceDate(pee.CreatedAt.Format(layout)),
		AccountID: pee.AccountID,
		OrgID:     pee.OrgID,
		Balances:  calculate(pee.Limits, pee.Balances),
		Version:   pee.Version,
	}
}

type ImpactEvent struct {
	Balance   string          `json:"balance"`
	Operation string          `json:"operation"`
	Amount    decimal.Decimal `json:"amount"`
	Rules     []string        `json:"rules,omitempty"`
}

func parseBalanceDate(d string) time.Time {
	dt, _ := time.Parse(layout, d)
	return dt.UTC()
}

func calculate(limits, balances map[string]decimal.Decimal) map[string]decimal.Decimal {
	calculated := make(map[string]decimal.Decimal)
	calculated[AvailableBalance] = limits[TotalLimit].Add(balances[Available])
	calculated[AvailableSavings] = balances[Savings]
	calculated[Holdfunds] = balances[Blocked]
	return calculated
}
