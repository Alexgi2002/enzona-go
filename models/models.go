package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Amount holds total as string and details
type Amount struct {
	Total   string  `json:"total"`
	Details Details `json:"details"`
}

// Details corresponds to shipping, discount, tip, tax as strings
type Details struct {
	Shipping string `json:"shipping"`
	Discount string `json:"discount"`
	Tip      string `json:"tip"`
	Tax      string `json:"tax"`
}

// Product is an item in the payment
type Product struct {
	Quantity    int    `json:"quantity"`
	Price       string `json:"price"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Tax         string `json:"tax"`
}

// PaymentRequest represents the request body for creating a payment
type PaymentRequest struct {
	MerchantUUID      string    `json:"merchant_uuid"`
	MerchantOpID      string    `json:"merchant_op_id"`
	Amount            Amount    `json:"amount"`
	Description       string    `json:"description"`
	ReturnURL         string    `json:"return_url"`
	Currency          Currency  `json:"currency"`
	Items             []Product `json:"items"`
	InvoiceNumber     string    `json:"invoice_number"`
	CancelURL         string    `json:"cancel_url"`
	BuyerIdentityCode string    `json:"buyer_identity_code"`
	TerminalID        string    `json:"terminal_id"`
}

// Currency represents supported currencies and marshals to/from JSON as a string.
type Currency string

const (
	CurrencyCUP Currency = "CUP"
	CurrencyCUC Currency = "CUC"
)

func (c Currency) String() string { return string(c) }

// MarshalJSON encodes the Currency as a JSON string.
func (c Currency) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(c))
}

// UnmarshalJSON decodes a JSON string into Currency. Unknown values are accepted as-is.
func (c *Currency) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	switch s {
	case "CUP":
		*c = CurrencyCUP
	case "CUC":
		*c = CurrencyCUC
	default:
		*c = Currency(s)
	}
	return nil
}

// Link represents hypermedia link
type Link struct {
	Rel    string `json:"rel"`
	Method string `json:"method"`
	Href   string `json:"href"`
}

// Payment is the response model
type Payment struct {
	TransactionUUID string    `json:"transaction_uuid"`
	CreatedAt       string    `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
	StatusCode      int       `json:"status_code"`
	Currency        string    `json:"currency"`
	StatusDenom     string    `json:"status_denom"`
	Status          string    `json:"status"`
	Description     string    `json:"description"`
	MerchantOpID    string    `json:"merchant_op_id"`
	PriceTotal      string    `json:"price_total"`
	Items           []Product `json:"items"`
	Links           []Link    `json:"links"`
}

func (p *Payment) FromJSON(b []byte) error {
	return json.Unmarshal(b, p)
}

// Basic validation for product
func (pr *Product) Validate() error {
	if pr.Quantity < 1 {
		return errors.New("quantity must be at least 1")
	}
	if pr.Price == "" {
		return errors.New("price must be provided")
	}
	return nil
}

// Helper to marshal PaymentRequest to JSON
func (r *PaymentRequest) ToJSON() ([]byte, error) {
	// Basic validation
	for _, it := range r.Items {
		if err := it.Validate(); err != nil {
			return nil, fmt.Errorf("invalid item: %w", err)
		}
	}
	return json.Marshal(r)
}
