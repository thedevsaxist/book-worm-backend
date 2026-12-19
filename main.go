package main

import (
	"book_worm_backend/api/middleware"
	"book_worm_backend/api/routes"
	"book_worm_backend/stores"
	"database/sql"
	"log"
	"net/http"
	"os"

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

	repositories := routes.Repositories{
		Auth:    &stores.AuthRepository{DB: db},
		Profile: &stores.ProfileRepository{DB: db},
	}

	log.Printf("Server running at http://localhost%v/\n", port)
	log.Fatal(http.ListenAndServe(port, middleware.LoadMiddlewares(routes.RegisterRoutes(&repositories))))
}
