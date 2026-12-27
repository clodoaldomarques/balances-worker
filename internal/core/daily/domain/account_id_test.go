package domain_test

import (
	"testing"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAccountID(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "canonical lowercase", raw: "00000000-0000-4000-8000-000000000001", want: "00000000-0000-4000-8000-000000000001"},
		{name: "uppercase normalized", raw: "6F1C3A52-9D1E-4F0B-8A5C-2B7E4C1D9F30", want: "6f1c3a52-9d1e-4f0b-8a5c-2b7e4c1d9f30"},
		{name: "nil uuid rejected", raw: "00000000-0000-0000-0000-000000000000", wantErr: true},
		{name: "missing", raw: "", wantErr: true},
		{name: "numeric", raw: "123", wantErr: true},
		{name: "malformed", raw: "not-a-uuid", wantErr: true},
		{name: "missing hyphens", raw: "00000000000040008000000000000001", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.ParseAccountID(tt.raw)
			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, domain.ErrInvalidAccountID, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
