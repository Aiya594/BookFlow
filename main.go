package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	_ "os/signal"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/config"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	db, err := config.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}

	var now time.Time
	if err := db.QueryRow("SELECT now()").Scan(&now); err != nil {
		log.Fatalf("query failed: %v", err)
	}

	log.Printf("DB OK. now=%s", now.Format(time.RFC3339))

	//go func() {
	//	log.Println("Starting server on http://localhost:8080")
	//	err := server.ListenAndServe()
	//	if err != nil && err != http.ErrServerClosed {
	//		log.Fatalf("Server failed: %v", err)
	//	}
	//}()

	//<-ctx.Done()
	//log.Println("Shutting down server...")
	//
	//ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	//defer cancel()

}
