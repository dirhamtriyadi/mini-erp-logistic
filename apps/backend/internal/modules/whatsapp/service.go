package whatsapp

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
)

var ErrUnavailable = errors.New("WhatsApp belum terhubung")
var ErrBusy = errors.New("Koneksi WhatsApp sedang diproses")

type Status struct {
	Provider    string     `json:"provider"`
	State       string     `json:"state"`
	Connected   bool       `json:"connected"`
	Paired      bool       `json:"paired"`
	Phone       string     `json:"phone,omitempty"`
	QR          string     `json:"qr,omitempty"`
	QRExpiresAt *time.Time `json:"qr_expires_at,omitempty"`
	Message     string     `json:"message"`
}

type Service struct {
	operations       sync.Mutex
	mu               sync.RWMutex
	client           *whatsmeow.Client
	store            *sqlstore.Container
	db               *sql.DB
	owner            *sql.Conn
	audit            *gorm.DB
	state            Status
	ctx              context.Context
	cancel           context.CancelFunc
	pairingCancel    context.CancelFunc
	connectionCancel context.CancelFunc
	closed           bool
}

func New(ctx context.Context, dsn string, audit *gorm.DB) (*Service, error) {
	db, store, err := openStore(dsn)
	if err != nil {
		return nil, err
	}
	owner, err := acquireOwner(ctx, db)
	if err != nil {
		db.Close()
		return nil, err
	}
	lifetime, cancel := context.WithCancel(ctx)
	s := &Service{db: db, store: store, owner: owner, audit: audit, ctx: lifetime, cancel: cancel, state: Status{Provider: "whatsmeow", State: "unpaired", Message: "Hubungkan nomor WhatsApp pengirim."}}
	if err = s.loadClient(); err != nil {
		s.Close()
		return nil, fmt.Errorf("load WhatsApp session (run migrate first): %w", err)
	}
	// Losing the advisory-lock connection invalidates ownership: stop this sender.
	go s.monitorOwner()
	if s.Status().Paired {
		s.Connect()
	}
	return s, nil
}

// Caller holds operations or is initializing before publication.
func (s *Service) loadClient() error {
	device, err := s.store.GetFirstDevice(s.ctx)
	if err != nil {
		return err
	}
	if device == nil {
		device = s.store.NewDevice()
	}
	client := whatsmeow.NewClient(device, waLog.Noop)
	client.EnableAutoReconnect = true
	client.AddEventHandler(func(event any) { s.event(client, event) })
	s.mu.Lock()
	s.client = client
	s.state.Paired = device.ID != nil
	s.state.Phone = ""
	if device.ID != nil {
		s.state.Phone = "+" + device.ID.User
		s.state.State = "disconnected"
	}
	s.mu.Unlock()
	return nil
}

func (s *Service) Status() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := s.state
	if out.QRExpiresAt != nil && time.Now().After(*out.QRExpiresAt) {
		out.QR = ""
		out.QRExpiresAt = nil
	}
	return out
}

func (s *Service) Connect() error {
	if !s.operations.TryLock() {
		return ErrBusy
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		s.operations.Unlock()
		return ErrUnavailable
	}
	if s.state.Connected || s.state.State == "connecting" || s.state.State == "pairing" {
		s.mu.Unlock()
		s.operations.Unlock()
		return nil
	}
	s.state.State = "connecting"
	s.state.Message = "Menghubungkan WhatsApp…"
	s.state.QR = ""
	s.state.QRExpiresAt = nil
	s.mu.Unlock()
	// The connection and QR channel outlive the initiating HTTP request.
	go func() {
		defer s.operations.Unlock()
		if s.pairingCancel != nil {
			s.pairingCancel()
			s.pairingCancel = nil
		}
		s.mu.RLock()
		client := s.client
		paired := s.state.Paired
		s.mu.RUnlock()
		if s.connectionCancel != nil {
			s.connectionCancel()
			s.connectionCancel = nil
		}
		client.Disconnect()
		if !paired {
			if err := s.loadClient(); err != nil {
				s.fail("Gagal memuat sesi WhatsApp.")
				return
			}
			s.mu.RLock()
			client = s.client
			s.mu.RUnlock()
			pairingCtx, cancel := context.WithCancel(s.ctx)
			s.pairingCancel = cancel
			channel, err := client.GetQRChannel(pairingCtx)
			if err != nil {
				cancel()
				s.fail("Gagal membuat QR. Coba hubungkan kembali.")
				return
			}
			go s.consumeQR(client, channel)
		}
		connectionCtx, cancelConnection := context.WithCancel(s.ctx)
		s.connectionCancel = cancelConnection
		deadline := time.AfterFunc(20*time.Second, cancelConnection)
		err := client.ConnectContext(connectionCtx)
		deadline.Stop()
		if err != nil {
			cancelConnection()
			if s.pairingCancel != nil {
				s.pairingCancel()
			}
			s.fail("Koneksi WhatsApp gagal. Periksa jaringan dan hubungkan kembali.")
		}
	}()
	return nil
}

func (s *Service) consumeQR(client *whatsmeow.Client, channel <-chan whatsmeow.QRChannelItem) {
	for item := range channel {
		s.mu.Lock()
		if s.closed || s.client != client {
			s.mu.Unlock()
			return
		}
		switch item.Event {
		case "code":
			if s.state.Paired || s.state.Connected {
				s.mu.Unlock()
				continue
			}
			expires := time.Now().Add(item.Timeout)
			s.state.QR = item.Code
			s.state.QRExpiresAt = &expires
			s.state.State = "pairing"
			s.state.Message = "Pindai QR dari WhatsApp → Perangkat tertaut."
		case "success":
			s.state.QR = ""
			s.state.QRExpiresAt = nil
			s.state.Paired = true
			if !s.state.Connected {
				s.state.State = "connecting"
				s.state.Message = "Pairing berhasil, menunggu koneksi…"
			}
		default:
			s.state.QR = ""
			s.state.QRExpiresAt = nil
			if !s.state.Connected {
				s.state.State = "disconnected"
				s.state.Message = "Pairing berakhir atau membutuhkan metode yang belum didukung. Klik Hubungkan untuk mencoba kembali."
			}
		}
		s.mu.Unlock()
	}
}

func (s *Service) event(client *whatsmeow.Client, event any) {
	action := ""
	s.mu.Lock()
	if s.closed || s.client != client {
		s.mu.Unlock()
		return
	}
	switch e := event.(type) {
	case *events.PairSuccess:
		s.state.Paired = true
		s.state.Phone = "+" + e.ID.User
		s.state.QR = ""
		s.state.QRExpiresAt = nil
		action = "whatsapp.paired"
	case *events.Connected:
		s.state.Connected = true
		s.state.Paired = true
		s.state.State = "connected"
		s.state.QR = ""
		s.state.QRExpiresAt = nil
		s.state.Message = "WhatsApp siap mengirim OTP."
		action = "whatsapp.connected"
	case *events.Disconnected:
		s.state.Connected = false
		s.state.State = "disconnected"
		s.state.Message = "Koneksi terputus. Menunggu reconnect atau hubungkan kembali."
		s.state.QR = ""
		s.state.QRExpiresAt = nil
		action = "whatsapp.disconnected"
	case *events.LoggedOut:
		s.state = Status{Provider: "whatsmeow", State: "unpaired", Message: "Sesi WhatsApp dicabut. Hubungkan ulang nomor pengirim."}
		action = "whatsapp.logged_out"
	case *events.ConnectFailure, *events.ClientOutdated, *events.StreamReplaced:
		s.state.Connected = false
		s.state.State = "disconnected"
		s.state.QR = ""
		s.state.QRExpiresAt = nil
		s.state.Message = "WhatsApp menolak koneksi. Periksa sesi/versi integrasi sebelum menghubungkan kembali."
		action = "whatsapp.connection_failed"
	}
	s.mu.Unlock()
	if action != "" {
		s.record(action)
	}
}

func (s *Service) fail(message string) {
	s.mu.Lock()
	s.state.Connected = false
	s.state.State = "disconnected"
	s.state.Message = message
	s.state.QR = ""
	s.state.QRExpiresAt = nil
	s.mu.Unlock()
	s.record("whatsapp.connection_failed")
}

func (s *Service) record(action string) {
	// Neither QR, OTP, session material nor message content is written to audit.
	status := s.Status()
	data, _ := json.Marshal(map[string]any{"state": status.State, "connected": status.Connected, "paired": status.Paired})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.audit.WithContext(ctx).Exec("INSERT INTO activity_logs(kind,actor_name,action,resource,after_data) VALUES ('data_change','system:whatsapp',?,'whatsapp_connection',?::jsonb)", action, string(data))
}

func (s *Service) Logout(ctx context.Context) error {
	if !s.operations.TryLock() {
		return ErrBusy
	}
	defer s.operations.Unlock()
	s.mu.RLock()
	client := s.client
	paired := s.state.Paired
	closed := s.closed
	s.mu.RUnlock()
	if closed {
		return ErrUnavailable
	}
	if s.pairingCancel != nil {
		s.pairingCancel()
		s.pairingCancel = nil
	}
	if paired {
		if !client.IsConnected() {
			return ErrUnavailable
		}
		if err := client.Logout(ctx); err != nil {
			return ErrUnavailable
		}
	} else {
		client.Disconnect()
	}
	s.mu.Lock()
	s.client = nil
	s.state = Status{Provider: "whatsmeow", State: "unpaired", Message: "Sesi dilepas. Hubungkan nomor pengirim bila diperlukan."}
	s.mu.Unlock()
	return s.loadClient()
}

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
var codePattern = regexp.MustCompile(`^[0-9]{6}$`)

func (s *Service) Ready() bool { status := s.Status(); return status.Connected && status.Paired }

func (s *Service) SendOTP(ctx context.Context, phone, code string) error {
	if !phonePattern.MatchString(phone) || !codePattern.MatchString(code) {
		return ErrUnavailable
	}
	timeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	for !s.operations.TryLock() {
		select {
		case <-timeout.Done():
			return ErrBusy
		case <-time.After(50 * time.Millisecond):
		}
	}
	defer s.operations.Unlock()
	if timeout.Err() != nil {
		return ErrBusy
	}
	s.mu.RLock()
	client := s.client
	connected := s.state.Connected
	closed := s.closed
	s.mu.RUnlock()
	if closed || !connected || client == nil || !client.IsConnected() || !client.IsLoggedIn() {
		return ErrUnavailable
	}
	if err := s.owner.PingContext(timeout); err != nil {
		go s.Close()
		return ErrUnavailable
	}
	_, err := client.SendMessage(timeout, types.NewJID(strings.TrimPrefix(phone, "+"), types.DefaultUserServer), &waE2E.Message{Conversation: proto.String("Kode OTP Mini ERP Anda: " + code + ". Berlaku 5 menit. Jangan bagikan kode ini kepada siapa pun.")})
	if err != nil {
		s.record("whatsapp.otp_failed")
		return ErrUnavailable
	}
	s.record("whatsapp.otp_accepted")
	return nil
}

func (s *Service) monitorOwner() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
			err := s.owner.PingContext(ctx)
			cancel()
			if err != nil {
				s.Close()
				return
			}
		}
	}
}

func (s *Service) Close() {
	s.cancel()
	s.operations.Lock()
	defer s.operations.Unlock()
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	client := s.client
	s.state.Connected = false
	s.state.State = "stopped"
	s.state.QR = ""
	s.state.QRExpiresAt = nil
	s.state.Message = "Layanan WhatsApp berhenti. Periksa backend."
	s.mu.Unlock()
	if s.pairingCancel != nil {
		s.pairingCancel()
	}
	if client != nil {
		client.Disconnect()
	}
	cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.owner.ExecContext(cleanup, "SELECT pg_advisory_unlock(417805)")
	s.owner.Close()
	s.db.Close()
}
