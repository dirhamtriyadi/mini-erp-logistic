package whatsapp

import (
	"testing"
	"time"
)

func TestStatusHidesExpiredQR(t *testing.T) {
	expired := time.Now().Add(-time.Second)
	service := &Service{state: Status{Provider: "whatsmeow", State: "pairing", QR: "sensitive-pairing-data", QRExpiresAt: &expired}}
	status := service.Status()
	if status.QR != "" || status.QRExpiresAt != nil {
		t.Fatal("expired pairing QR exposed")
	}
	if service.Ready() {
		t.Fatal("unpaired service reports ready")
	}
}
