// devpg arranca um Postgres embutido para desenvolvimento e testes locais
// sem Docker. Corre as migrations e fica vivo até receber SIGINT/SIGTERM.
//
// Uso: go run ./tools/devpg
// DATABASE_URL: postgres://futuro:futuro_dev@localhost:5433/futuro?sslmode=disable
package main

import (
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Username("futuro").
		Password("futuro_dev").
		Database("futuro").
		Port(5433).
		Version(embeddedpostgres.V16))

	if err := pg.Start(); err != nil {
		log.Fatalf("falha ao arrancar postgres embutido: %v", err)
	}
	log.Println("postgres embutido a escutar em :5433")

	dsn := "postgres://futuro:futuro_dev@localhost:5433/futuro?sslmode=disable"

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		_ = pg.Stop()
		log.Fatalf("falha ao ligar: %v", err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		_ = pg.Stop()
		log.Fatalf("goose dialect: %v", err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		_ = pg.Stop()
		log.Fatalf("migrations: %v", err)
	}
	_ = db.Close()
	log.Println("migrations aplicadas — DATABASE_URL=" + dsn)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	if err := pg.Stop(); err != nil {
		log.Fatalf("falha ao parar: %v", err)
	}
	log.Println("postgres embutido parado")
}
