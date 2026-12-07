package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Notifier struct {
	WebhookURL string
	Client     *http.Client
}

func NewNotifier() *Notifier {
	return &Notifier{
		WebhookURL: os.Getenv("NOTIFY_WEBHOOK_URL"),
		Client:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (n *Notifier) SendStatusChange(ctx context.Context, orderNumber, phone, email, status, note string) {
	payload := map[string]string{
		"order_number": orderNumber,
		"phone":        phone,
		"email":        email,
		"status":       status,
		"note":         note,
	}
	if n.WebhookURL == "" {
		log.Printf("[NOTIFY] Order %s -> %s (WA: %s, Email: %s) | %s", orderNumber, status, phone, email, note)
		return
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.WebhookURL, bytes.NewReader(b))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := n.Client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}
