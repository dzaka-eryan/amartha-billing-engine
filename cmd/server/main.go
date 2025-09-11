// File: cmd/server/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	billingPostgres "github.com/dzaka-eryan/amartha-billing-engine/internal/billing/adapter/driven/pg"
	billingKafka "github.com/dzaka-eryan/amartha-billing-engine/internal/billing/adapter/driving/kafka"
	billingService "github.com/dzaka-eryan/amartha-billing-engine/internal/billing/core/service"
	loanKafka "github.com/dzaka-eryan/amartha-billing-engine/internal/loan/adapters/driven/kafka"
	loanPostgres "github.com/dzaka-eryan/amartha-billing-engine/internal/loan/adapters/driven/pg"
	loanHttp "github.com/dzaka-eryan/amartha-billing-engine/internal/loan/adapters/driving/http"
	loanService "github.com/dzaka-eryan/amartha-billing-engine/internal/loan/core/service"
	"github.com/dzaka-eryan/amartha-billing-engine/pkg/database"
	"github.com/dzaka-eryan/amartha-billing-engine/pkg/eventbus"
	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
)

func main() {
	// --- Konfigurasi ---
	if err := godotenv.Load(); err != nil {
		// Pesan ini hanya peringatan, karena di produksi kita mungkin tidak pakai file .env
		log.Println("Peringatan: Tidak dapat menemukan file .env, menggunakan environment variables sistem.")
	}

	// --> 4. Ganti semua konfigurasi yang di-hardcode
	// Ambil konfigurasi dari environment variables yang sudah dimuat oleh godotenv
	dsn := os.Getenv("DB_DSN")
	kafkaBrokersEnv := os.Getenv("KAFKA_BROKERS")
	// apiPort := os.Getenv("API_PORT")
	if dsn == "" {
		log.Fatal("Error: DB_DSN harus diset di file .env atau environment variable.")
	}
	if kafkaBrokersEnv == "" {
		kafkaBrokersEnv = "localhost:9092" // Nilai default jika tidak diset
	}

	var kafkaBrokers = strings.Split(kafkaBrokersEnv, ",")
	ctx, cancel := context.WithCancel(context.Background())

	// --- Wiring / Dependency Injection ---
	dbPool, err := database.NewConnection(ctx, dsn)
	if err != nil {
		log.Fatalf("Gagal konek ke DB: %v", err)
	}
	defer dbPool.Close()

	// 1. Adapters Sekunder (Output)
	loanRepo := loanPostgres.NewLoanRepository(dbPool)
	billingRepo := billingPostgres.NewScheduleRepository(dbPool)
	kafkaWriter := eventbus.NewKafkaWriter(kafkaBrokers)
	eventPublisher := loanKafka.NewEventPublisher(kafkaWriter)

	// 2. Services (Core Logic)
	loanSvc := loanService.New(loanRepo, eventPublisher)
	billingSvc := billingService.New(billingRepo)

	// 3. Adapters Primer (Input)
	loanHandler := loanHttp.NewLoanHandler(loanSvc)
	kafkaReader := eventbus.NewKafkaReader(kafkaBrokers, eventbus.LoanCreatedTopic, "billing-group")
	billingConsumer := billingKafka.NewLoanEventHandler(billingSvc, kafkaReader)

	// --- Jalankan Aplikasi ---
	go billingConsumer.Run(ctx)

	router := gin.Default()
	router.POST("/loans", loanHandler.CreateLoan)

	go func() {
		fmt.Println("🚀 Server API siap di http://localhost:8080")
		if err := router.Run(":8080"); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Gagal menjalankan server: %v", err)
		}
	}()

	// --- Graceful Shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("\n🛑 Mematikan server...")
	cancel() // Memberi sinyal ke consumer untuk berhenti

	if err := kafkaWriter.Close(); err != nil {
		log.Printf("Gagal menutup kafka writer: %v\n", err)
	}
	if err := kafkaReader.Close(); err != nil {
		log.Printf("Gagal menutup kafka reader: %v\n", err)
	}
	fmt.Println("Server berhasil dimatikan.")
}
