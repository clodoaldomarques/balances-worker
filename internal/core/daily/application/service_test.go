package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestService_UpdateExistingBalance(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(ctrl *gomock.Controller) *Service
		fields func() domain.Balance
		want   func(t *testing.T, err error)
	}{
		{
			name: "when update existing balance without error",
			setup: func(ctrl *gomock.Controller) *Service {
				m := ports.NewMockDailyBalanceRepository(ctrl)
				m.EXPECT().RetrieveLastBalance(gomock.Any(), gomock.Eq("00000000-0000-4000-8000-000000000001"), gomock.Eq("TN-Test")).Return(buildFakeBalance("2024-12-01"), nil).Times(1)
				m.EXPECT().UpdateExistingBalance(gomock.Any(), gomock.Any()).Return(nil).Times(1)
				return NewService(m)
			},
			fields: func() domain.Balance {
				return buildFakeBalance("2024-12-01")
			},
			want: func(t *testing.T, err error) {
				assert.Nil(t, err)
			},
		},
		{
			name: "when fill latest balances",
			setup: func(ctrl *gomock.Controller) *Service {
				m := ports.NewMockDailyBalanceRepository(ctrl)
				m.EXPECT().RetrieveLastBalance(gomock.Any(), gomock.Eq("00000000-0000-4000-8000-000000000001"), gomock.Eq("TN-Test")).Return(buildFakeBalance("2024-12-01"), nil).Times(1)
				m.EXPECT().SaveNewBalance(gomock.Any(), gomock.Any()).Return(nil).Times(9)
				return NewService(m)
			},
			fields: func() domain.Balance {
				return buildFakeBalance("2024-12-10")
			},
			want: func(t *testing.T, err error) {
				assert.Nil(t, err)
			},
		},
		{
			name: "when update existing balance with retrieve error",
			setup: func(ctrl *gomock.Controller) *Service {
				m := ports.NewMockDailyBalanceRepository(ctrl)
				m.EXPECT().RetrieveLastBalance(gomock.Any(), gomock.Eq("00000000-0000-4000-8000-000000000001"), gomock.Eq("TN-Test")).Return(domain.Balance{}, errors.New("not found")).Times(1)
				return NewService(m)
			},
			fields: func() domain.Balance {
				return buildFakeBalance("2024-12-01")
			},
			want: func(t *testing.T, err error) {
				assert.Equal(t, "not found", err.Error())
			},
		},
		{
			name: "when update existing balance with update error",
			setup: func(ctrl *gomock.Controller) *Service {
				m := ports.NewMockDailyBalanceRepository(ctrl)
				m.EXPECT().RetrieveLastBalance(gomock.Any(), gomock.Eq("00000000-0000-4000-8000-000000000001"), gomock.Eq("TN-Test")).Return(buildFakeBalance("2024-12-01"), nil).Times(1)
				m.EXPECT().UpdateExistingBalance(gomock.Any(), gomock.Any()).Return(errors.New("fail")).Times(1)
				return NewService(m)
			},
			fields: func() domain.Balance {
				return buildFakeBalance("2024-12-01")
			},
			want: func(t *testing.T, err error) {
				assert.Equal(t, "fail", err.Error())
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			s := tt.setup(ctrl)
			err := s.UpdateExistingBalance(context.Background(), tt.fields())
			tt.want(t, err)
		})
	}
}

func buildFakeBalance(d string) domain.Balance {
	date, _ := time.Parse("2006-01-02", d)
	return domain.Balance{
		Date:      date,
		AccountID: "00000000-0000-4000-8000-000000000001",
		OrgID:     "TN-Test",
		Balances: map[string]decimal.Decimal{
			"Saldo": decimal.NewFromInt(10),
		},
		Version: 1,
	}
}
