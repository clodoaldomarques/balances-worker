package daily

// DailyBalanceResponse is the HTTP representation of one daily balance row.
type DailyBalanceResponse struct {
	Date      string            `json:"date"`
	AccountID int64             `json:"account_id"`
	OrgID     string            `json:"org_id"`
	Balances  map[string]string `json:"balances"`
	Version   int64             `json:"version"`
}

// DailyBalancesResponse is the list envelope returned by the query endpoint.
type DailyBalancesResponse struct {
	Data []DailyBalanceResponse `json:"data"`
}
