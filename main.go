package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"table-asset-coverage/src/database"
	"table-asset-coverage/src/routes"
	"table-asset-coverage/src/seed"
)

func main() {
	initFlag := flag.Bool("init", false, "Initialize database with seed data")
	port := flag.String("port", "8080", "Server port")
	dbPath := flag.String("db", "./coverage.db", "Database file path")
	flag.Parse()

	if dbEnv := os.Getenv("DB_PATH"); dbEnv != "" {
		*dbPath = dbEnv
	}
	if portEnv := os.Getenv("PORT"); portEnv != "" {
		*port = portEnv
	}

	if err := database.InitDB(*dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	if err := database.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if *initFlag {
		log.Println("Running seed data...")
		if err := seed.RunSeed(database.GetDB()); err != nil {
			log.Fatalf("Failed to run seed: %v", err)
		}
		log.Println("Seed data completed")
		return
	}

	router := routes.SetupRouter()

	addr := fmt.Sprintf(":%s", *port)
	log.Printf("Server starting on %s", addr)
	log.Printf("API documentation available at http://localhost%s/api/v1", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
