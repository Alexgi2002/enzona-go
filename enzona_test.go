package enzona

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/AlexGI2002/enzona-go/models"
)

func init() {
	// Try to load .env file if it exists
	content, err := os.ReadFile(".env")
	if err == nil {
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				// remove quotes if present
				value = strings.Trim(value, `"'`)
				os.Setenv(key, value)
			}
		}
	}
}

func TestIntegrationAuthenticate(t *testing.T) {
	key := os.Getenv("ENZONA_CONSUMER_KEY")
	secret := os.Getenv("ENZONA_CONSUMER_SECRET")
	if key == "" || secret == "" {
		t.Skip("ENZONA_CONSUMER_KEY and ENZONA_CONSUMER_SECRET not set, skipping integration test")
	}

	m := NewMerchantInfo(key, secret, true)
	err := m.Authenticate()
	if err != nil {
		t.Fatalf("Authentication failed with provided credentials: %v", err)
	}

	tok, err := m.GetToken()
	if err != nil {
		t.Fatalf("Failed to get token: %v", err)
	}
	if tok == "" {
		t.Fatal("Token is empty")
	}
}

func TestCreatePaymentAndToken(t *testing.T) {
	// Mock token server and payment endpoints
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"access_token": "fake-token", "expires_in": 60000})
	})
	mux.HandleFunc("/payment/v1.0.0/payments", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-token" {
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"transaction_uuid": "tx-1", "price_total": "10.00"})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Point client at test server
	os.Setenv("ENZONA_API_HOST", srv.URL)

	m := NewMerchantInfo("k", "s", true)
	client := NewEnzona(m)

	pr := &models.PaymentRequest{MerchantUUID: "m", MerchantOpID: "o", Amount: models.Amount{Total: "10.00"}, Items: []models.Product{{Quantity: 1, Price: "10.00", Name: "it"}}}
	p, err := client.CreatePayment(pr)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if p.TransactionUUID != "tx-1" {
		t.Fatalf("unexpected tx id: %s", p.TransactionUUID)
	}
}
