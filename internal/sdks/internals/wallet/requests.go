package wallet

// WithdrawRequest is the wallet withdraw payload.
type WithdrawRequest struct {
	UserID int64  `json:"user_id"`
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}
