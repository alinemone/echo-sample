package wallet

// Balance is the wallet balance resource.
type Balance struct {
	UserID    int64 `json:"user_id"`
	Available int64 `json:"available"`
	Blocked   int64 `json:"blocked"`
}
