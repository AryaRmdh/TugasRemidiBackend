package main 

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"tiket-acara/internal/handler"
	"tiket-acara/internal/repository"
	"tiket-acara/internal/service"
)

func main(){
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL belum di-set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("gagal membuat pool:", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("database tidak bisa dihubungi:", err)
	}

	eventRepo := repository.NewEventRepository()
	bookingRepo := repository.NewBookingRepository()
	svc := service.NewBookingService(pool, eventRepo, bookingRepo)
	h := handler.New(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /events", h.ListEvents)
	mux.HandleFunc("POST /bookings", h.CreateBooking)
	mux.HandleFunc("GET /bookings/{id}", h.GetBooking)

	log.Println("API berjalan di http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}