package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	gen "github.com/zerozero-0-0/fitmentor/api/gen"
	"github.com/zerozero-0-0/fitmentor/api/internal/db"
	"github.com/zerozero-0-0/fitmentor/api/internal/handler"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}

	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	googleClientID := os.Getenv("GOOGLE_CLIENT_ID")
	if googleClientID == "" {
		log.Fatal("GOOGLE_CLIENT_ID is not set")
	}

	store := db.NewPostgresStore(pool)
	h := handler.NewHandler(store, googleClientID)

	srv, err := gen.NewServer(h, h)
	if err != nil {
		log.Fatalf("failed to create server: %v", err)
	}

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	// r := chi.NewRouter()
	// r.Use(middleware.Logger)
	// r.Use(middleware.Recoverer)

	// r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
	// 	w.WriteHeader(http.StatusOK)
	// 	fmt.Fprintln(w, "ok")
	// })

	// log.Printf("server running on :%s", port)
	// log.Fatal(http.ListenAndServe(":"+port, r))
	log.Printf("server running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, srv))
}