package main

import (
	"fmt"
	"os"

	"github.com/AlexGI2002/enzona-go"
	"github.com/AlexGI2002/enzona-go/models"
)

func main() {
	key := os.Getenv("ENZONA_CONSUMER_KEY")
	secret := os.Getenv("ENZONA_CONSUMER_SECRET")
	if key == "" || secret == "" {
		fmt.Println("Set ENZONA_CONSUMER_KEY and ENZONA_CONSUMER_SECRET to run this example")
		return
	}
	m := enzona.NewMerchantInfo(key, secret, true)
	client := enzona.NewEnzona(m)

	pr := &models.PaymentRequest{
		MerchantUUID: "merchant-uuid",
		MerchantOpID: "op-123",
		Amount:       models.Amount{Total: "10.00", Details: models.Details{Shipping: "0.00", Discount: "0.00", Tip: "0.00", Tax: "0.00"}},
		Description:  "Example payment",
		ReturnURL:    "https://example.com/return",
		Currency:     "CUP",
		Items:        []models.Product{{Quantity: 1, Price: "10.00", Name: "Item 1", Description: "desc", Tax: "0.00"}},
	}

	p, err := client.CreatePayment(pr)
	if err != nil {
		fmt.Println("create failed:", err)
		return
	}
	fmt.Printf("Created payment: %+v\n", p)
}
