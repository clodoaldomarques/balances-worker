package mysql

import (
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/core-sdk/pkg/commons"
)

type Balance struct {
	Date      time.Time          `json:"date"`
	AccountID int64              `json:"account_id"`
	OrgID     string             `json:"org_id"`
	Balances  commons.DecimalMap `json:"balances"`
	Version   int64              `json:"version"`
}

func (b Balance) toEntity() domain.Balance {
	return domain.Balance{
		Date:      b.Date,
		AccountID: b.AccountID,
		OrgID:     b.OrgID,
		Balances:  b.Balances,
		Version:   b.Version,
	}
}

func buildBalanceTable(b domain.Balance) Balance {
	return Balance{
		Date:      b.Date,
		AccountID: b.AccountID,
		OrgID:     b.OrgID,
		Balances:  b.Balances,
		Version:   b.Version,
	}
}
