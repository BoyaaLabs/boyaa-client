package types

// Body represents the block body (transactions, uncles, withdrawals).
type Body struct {
	Transactions []*Transaction
	Uncles       []*Header
	Withdrawals  []*Withdrawal
}
