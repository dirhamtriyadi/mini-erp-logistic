package main

import (
	"context"
	"fmt"
	"log"
	"mini-erp/backend/internal/httpapi"
	"mini-erp/backend/internal/modules/whatsapp"
	"mini-erp/backend/internal/platform/database"
	"mini-erp/backend/seeders"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"
)

// @title Mini ERP Logistics API
// @version 0.4.0
// @description REST API with database RBAC. JSON uses data/meta/error envelopes; 204 and XLSX downloads have no JSON envelope. Supply Authorization: Bearer TOKEN. Changing access is effective on the next request.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter Bearer followed by the JWT from the login response.
func main() {
	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	sql, _ := db.DB()
	defer sql.Close()
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			err = database.Migrate(db)
			if err == nil {
				err = whatsapp.Migrate(context.Background(), os.Getenv("DATABASE_URL"))
			}
		case "seed":
			name := ""
			if len(os.Args) > 2 {
				name = os.Args[2]
			}
			if name == "--list" {
				for _, seeder := range seeders.Registry() {
					fmt.Println(seeder.Name)
				}
				return
			}
			err = seeders.Run(db, name)
		default:
			log.Fatal("unknown command")
		}
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Getenv("JWT_SECRET")) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 characters")
	}
	if os.Getenv("APP_ENV") == "production" && os.Getenv("WEB_ORIGIN") == "" {
		log.Fatal("WEB_ORIGIN required")
	}
	provider := os.Getenv("OTP_PROVIDER")
	if provider == "" {
		provider = "disabled"
	}
	var messaging *whatsapp.Service
	switch provider {
	case "disabled":
	case "whatsmeow":
		messaging, err = whatsapp.New(context.Background(), os.Getenv("DATABASE_URL"), db)
		if err != nil {
			log.Fatal(err)
		}
		defer messaging.Close()
	case "console":
		if os.Getenv("APP_ENV") == "production" {
			log.Fatal("console OTP provider is forbidden in production")
		}
	default:
		log.Fatal("OTP_PROVIDER must be disabled, whatsmeow or console")
	}
	server := &http.Server{Addr: ":8080", Handler: httpapi.New(db, messaging), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		log.Print(err)
	}
}
