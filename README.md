# Enzona Go client

This repository contains a minimal, idiomatic Go port of the Dart `enzona_payments` client. It implements the core models, authentication (OAuth token), and the main payment operations against the Enzona REST API: create, get, complete and cancel payments.

Key points
- Package: `github.com/alexgi/enzona/enzona` (module root: `github.com/alexgi/enzona`).
- Configurable API host via `ENZONA_API_HOST` (useful for tests against `httptest`).
- TLS verification is skipped by default in this port for parity with the original Dart behavior; you can disable that by passing `skipTLS=false` when creating `MerchantInfo`.

Quick start

1. Build and run tests:

```bash
cd enzona_go
go test ./...
```

2. Example usage (see `examples/main.go`):

```go
package main

import (
	"fmt"
	"os"

	enzona "github.com/alexgi/enzona/enzona"
	"github.com/alexgi/enzona/enzona/models"
)

func main() {
	key := os.Getenv("ENZONA_CONSUMER_KEY")
	secret := os.Getenv("ENZONA_CONSUMER_SECRET")
	m := enzona.NewMerchantInfo(key, secret, true) // skipTLS=true
	client := enzona.NewEnzona(m)

	req := &models.PaymentRequest{
		MerchantUUID: "merchant-uuid",
		MerchantOpID: "op-123",
		Amount: models.Amount{Total: "10.00", Details: models.Details{Shipping: "0.00", Discount: "0.00", Tip: "0.00", Tax: "0.00"}},
		Description: "Compra ejemplo",
		ReturnURL: "https://example.com/return",
		Currency: models.CurrencyCUP,
		Items: []models.Product{{Quantity: 1, Price: "10.00", Name: "Item 1", Description: "desc", Tax: "0.00"}},
	}
	p, err := client.CreatePayment(req)
	if err != nil {
		fmt.Println("create payment error:", err)
		return
	}
	fmt.Printf("payment: %+v\n", p)
}
```

Models and types
- `models.PaymentRequest` — request payload for creating payments.
- `models.Amount`, `models.Details`, `models.Product` — amount breakdown and items.
- `models.Currency` — a typed enum (`CurrencyCUP`, `CurrencyCUC`) that marshals to/from JSON as a string.

Testing
- Tests use `net/http/httptest` and `ENZONA_API_HOST` to point the client to a local mock server.

Next steps
- Expand validations and enum mappings (status codes, status denom).
- Add more unit tests for `complete`/`cancel` flows and error cases.

