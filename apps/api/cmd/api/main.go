package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/pressly/goose/v3"

	"github.com/futuro-remit/futuro/internal/connectors/mock"
	"github.com/futuro-remit/futuro/internal/ledger"
	"github.com/futuro-remit/futuro/internal/platform/config"
	"github.com/futuro-remit/futuro/internal/platform/db"
	"github.com/futuro-remit/futuro/internal/platform/telemetry"
	"github.com/futuro-remit/futuro/internal/remittance"
)

//go:embed ../../migrations/*.sql
var migrationsFS embed.FS

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuração inválida: %v", err)
	}

	shutdown, err := telemetry.Init(ctx)
	if err != nil {
		log.Fatalf("falha ao iniciar telemetria: %v", err)
	}
	defer shutdown(ctx)

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("falha à base de dados: %v", err)
	}
	defer pool.Close()

	// Executa migrations automaticamente no arranque
	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("goose dialect: %v", err)
	}
	sqlDB, err := pool.Acquire(ctx)
	if err != nil {
		log.Fatalf("falha ao adquirir ligação para migrations: %v", err)
	}
	if err := goose.Up(sqlDB.Conn(), "migrations"); err != nil {
		log.Fatalf("falha nas migrations: %v", err)
	}
	sqlDB.Release()

	// Composição de dependências
	ledgerSvc := ledger.NewPostgresService(pool)
	remittanceRepo := remittance.NewPostgresRepository(pool)

	collectionMock := &mock.CollectionMock{}
	payoutMock := &mock.PayoutMock{}
	fxMock := &mock.FxMock{}
	kycMock := &mock.KYCMock{}
	amlMock := &mock.AMLMock{BlockedNames: cfg.AMLBlockedNames}

	saga := remittance.NewSaga(remittanceRepo, ledgerSvc, collectionMock, payoutMock, fxMock, amlMock)
	_ = kycMock // usado nos handlers de customer
	_ = saga

	// Router
	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok"}`)
	})

	// TODO Marco 1: registar handlers de customer, remittance, beneficiary
	// r.Mount("/v1", apiHandler)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.ServerPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("FUTURO API a escutar em :%d", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("servidor HTTP: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("A desligar servidor...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown forçado: %v", err)
	}
	log.Println("Servidor desligado.")
}
