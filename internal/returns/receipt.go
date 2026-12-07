package returns

// Receipt is the receipt printed by the return machine.
type Receipt struct {
	// Lines holds one line per returned product.
	Lines []Line `json:"lines"`
	// TotalDepositCents is the deposit to be paid out, in cents.
	TotalDepositCents int `json:"totalDepositCents"`
}

// Line is one line on the receipt.
type Line struct {
	// ProductID is the article number.
	ProductID string `json:"productId"`
	// ProductName is the label as printed on the receipt.
	ProductName string `json:"productName"`
	// Quantity is the number of items returned.
	Quantity int `json:"quantity"`
	// DepositPerItemCents is the deposit per item, in cents.
	DepositPerItemCents int `json:"depositPerItemCents"`
	// DepositCents is the deposit for this line, in cents.
	DepositCents int `json:"depositCents"`
}
