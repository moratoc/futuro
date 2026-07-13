package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	futuroapi "github.com/futuro-remit/futuro/internal/api"
	"github.com/futuro-remit/futuro/internal/connectors"
	"github.com/futuro-remit/futuro/internal/connectors/mock"
	"github.com/futuro-remit/futuro/internal/customer"
	"github.com/futuro-remit/futuro/internal/demo"
	"github.com/futuro-remit/futuro/internal/ledger"
	"github.com/futuro-remit/futuro/internal/platform/circuit"
	"github.com/futuro-remit/futuro/internal/platform/config"
	"github.com/futuro-remit/futuro/internal/platform/db"
	"github.com/futuro-remit/futuro/internal/platform/limits"
	"github.com/futuro-remit/futuro/internal/platform/outbox"
	"github.com/futuro-remit/futuro/internal/platform/telemetry"
	"github.com/futuro-remit/futuro/internal/reconciliation"
	"github.com/futuro-remit/futuro/internal/remittance"
)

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

	// Executa migrations no arranque usando a stdlib connection para goose
	sqlDB := stdlib.OpenDBFromPool(pool)
	goose.SetBaseFS(nil) // usa sistema de ficheiros real
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("goose dialect: %v", err)
	}
	if err := goose.Up(sqlDB, "migrations"); err != nil {
		log.Fatalf("falha nas migrations: %v", err)
	}

	// --- Composição de dependências ---

	ledgerSvc := ledger.NewPostgresService(pool)
	customerSvc := customer.NewPostgresService(pool)

	// Conectores mock envolvidos em circuit breakers: 5 falhas consecutivas
	// abrem o circuito por 30 s; cada chamada tem timeout de 10 s.
	collectionConn := connectors.NewCollectionWithBreaker(&mock.CollectionMock{},
		circuit.New("collection", 5, 30*time.Second, 10*time.Second))
	payoutConn := connectors.NewPayoutWithBreaker(&mock.PayoutMock{},
		circuit.New("payout", 5, 30*time.Second, 10*time.Second))
	fxConn := connectors.NewFxWithBreaker(&mock.FxMock{},
		circuit.New("fx", 5, 30*time.Second, 5*time.Second))
	kycMock := &mock.KYCMock{}
	amlMock := &mock.AMLMock{BlockedNames: cfg.AMLBlockedNames}

	kycService := customer.NewKYCService(customerSvc, ledgerSvc, kycMock)

	limitsChecker := limits.NewChecker(pool)
	outboxStore := outbox.NewStore(pool)

	webhookEndpoint := cfg.WebhookEndpoint
	webhookDispatcher := outbox.NewWebhookDispatcher(webhookEndpoint, cfg.WebhookSecret)
	outboxWorker := outbox.NewWorker(outboxStore, webhookDispatcher.Dispatch, 5*time.Second, 50)
	go outboxWorker.Run(ctx)

	remittanceRepo := remittance.NewPostgresRepository(pool)
	saga := remittance.NewSaga(remittanceRepo, pool, ledgerSvc, limitsChecker, outboxStore,
		collectionConn, payoutConn, fxConn, amlMock)

	// --- Handlers ---

	reconService := reconciliation.NewService(pool)

	var demoService futuroapi.DemoResetter
	if cfg.DemoMode {
		demoService = demo.NewService(pool, kycService, saga)
		log.Println("DEMO_MODE activo: POST /v1/admin/demo/reset disponível")
	}

	customerHandler := futuroapi.NewCustomerHandler(kycService, customerSvc)
	remittanceHandler := futuroapi.NewRemittanceHandler(saga, remittanceRepo, customerSvc, pool)
	adminHandler := futuroapi.NewAdminHandler(remittanceRepo, reconService, pool, demoService)

	router := futuroapi.NewRouter(cfg.APIKey, customerHandler, remittanceHandler, adminHandler)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.ServerPort),
		Handler:      router,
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
