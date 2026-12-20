package identity

import (
	"context"
	"errors"
	"mini-erp/backend/internal/platform/database"
	"mini-erp/backend/internal/testutil"
	"testing"
)

type fakeSender struct {
	ready bool
	fail  bool
	phone string
	code  string
	calls int
}

func (s *fakeSender) Ready() bool { return s.ready }
func (s *fakeSender) SendOTP(_ context.Context, phone, code string) error {
	s.calls++
	s.phone = phone
	s.code = code
	if s.fail {
		return errors.New("delivery unavailable")
	}
	return nil
}

func TestOTPDeliveryPostgres(t *testing.T) {
	db := testutil.Database(t)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	sender := &fakeSender{}
	auth := Auth{DB: db, Sender: sender, Production: true}
	phone := "+6281234567001"
	if _, err := auth.RequestOTP(phone); !errors.Is(err, ErrOTPDelivery) {
		t.Fatal("offline sender accepted OTP")
	}
	var count int64
	if err := db.Table("otp_challenges").Count(&count).Error; err != nil || count != 0 {
		t.Fatal("offline delivery created challenge", err)
	}
	sender.ready = true
	sender.fail = true
	if _, err := auth.RequestOTP(phone); !errors.Is(err, ErrOTPDelivery) {
		t.Fatal("failed delivery accepted")
	}
	if auth.VerifyOTP(phone, sender.code) {
		t.Fatal("failed delivery left valid challenge")
	}
	sender.fail = false
	exposed, err := auth.RequestOTP(phone)
	if err != nil || exposed != "" || sender.phone != phone || len(sender.code) != 6 {
		t.Fatal("invalid real-provider OTP response", err)
	}
	if _, err = auth.RequestOTP(phone); !errors.Is(err, ErrOTPCooldown) {
		t.Fatal("resend cooldown missing")
	}
	if !auth.VerifyOTP(phone, sender.code) || auth.VerifyOTP(phone, sender.code) {
		t.Fatal("OTP is not one-time")
	}
	// Development with a real sender must also never expose the code in the response.
	auth.Production = false
	exposed, err = auth.RequestOTP(phone)
	if err != nil || exposed != "" {
		t.Fatal("real-provider development leaked OTP", err)
	}
}
