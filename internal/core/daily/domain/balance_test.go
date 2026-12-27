package domain

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestCalculate(t *testing.T) {
	t.Run("derives the canonical balance keys", func(t *testing.T) {
		got := calculate(
			map[string]decimal.Decimal{TotalLimit: decimal.NewFromInt(100)},
			map[string]decimal.Decimal{
				Available: decimal.NewFromInt(20),
				Savings:   decimal.NewFromInt(30),
				Blocked:   decimal.NewFromInt(5),
			},
		)

		assert.Equal(t, decimal.NewFromInt(120), got[AvailableBalance])
		assert.Equal(t, decimal.NewFromInt(30), got[AvailableSavings])
		assert.Equal(t, decimal.NewFromInt(5), got[Holdfunds])
	})

	t.Run("uses zero for missing keys", func(t *testing.T) {
		got := calculate(nil, nil)

		assert.True(t, got[AvailableBalance].IsZero())
		assert.True(t, got[AvailableSavings].IsZero())
		assert.True(t, got[Holdfunds].IsZero())
	})
}

func TestCreateAccountEvent_ToDailyBalance(t *testing.T) {
	brt := time.FixedZone("BRT", -3*60*60)
	event := CreateAccountEvent{
		AccountID: "00000000-0000-4000-8000-000000000001",
		OrgID:     "TN-Test",
		Limits:    map[string]decimal.Decimal{TotalLimit: decimal.NewFromInt(100)},
		Balances: map[string]decimal.Decimal{
			Available: decimal.NewFromInt(20),
			Savings:   decimal.NewFromInt(30),
			Blocked:   decimal.NewFromInt(5),
		},
		CreatedAt: time.Date(2024, 12, 5, 23, 30, 0, 0, brt),
		Version:   7,
	}

	got := event.ToDailyBalance()

	assert.Equal(t, time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC), got.Date)
	assert.Equal(t, "00000000-0000-4000-8000-000000000001", got.AccountID)
	assert.Equal(t, "TN-Test", got.OrgID)
	assert.Equal(t, int64(7), got.Version)
	assert.Equal(t, decimal.NewFromInt(120), got.Balances[AvailableBalance])
}
