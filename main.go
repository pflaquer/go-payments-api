package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// PayPalWebhook matches the structure of a PayPal v2 Capture event
type PayPalWebhook struct {
	EventType string `json:"event_type"`
	Resource  struct {
		Amount struct {
			Value    string `json:"value"`
			Currency string `json:"currency_code"`
		} `json:"amount"`
	} `json:"resource"`
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload PayPalWebhook
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	// Logic: Extract amount if it's a completed payment
	if payload.EventType == "PAYMENT.CAPTURE.COMPLETED" {
		amount := payload.Resource.Amount.Value
		currency := payload.Resource.Amount.Currency
		fmt.Printf("Success: Received %s %s\n", amount, currency)
		
		// Insert database logic here (e.g., update user balance)
	}

	// Return 200 OK so PayPal knows the webhook was received
	w.WriteHeader(http.StatusOK)
}

func main() {
	// Get port from environment (Render provides this) or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/paypal-webhook", webhookHandler)

	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
