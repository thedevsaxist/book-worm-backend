package main

import (
	"book_worm_backend/api/middleware"
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Print("Database connection successful")

	port := os.Getenv("PORT")

	if port == "" {
		log.Fatal("No port found")
	}

	router := mux.NewRouter().StrictSlash(true)

	log.Printf("Server running at http://localhost%v/\n", port)
	log.Fatal(http.ListenAndServe(port, middleware.LoadMiddlewares(router)))
}
