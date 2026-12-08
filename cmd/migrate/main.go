package main

import (
	"fmt"
	"log"
	"os"

	"github.com/TanmayChaurasia24/olx-api/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	fmt.Println(os.Args)
	if len(os.Args) < 2 {
		fmt.Println("Please provide a migration direction (up or down)")
		os.Exit(1)
	}

	cfg := config.MustLoad()

	m, err := migrate.New(
		"file://migrations",
		cfg.DatabaseUrl)
	if err != nil {
		fmt.Println("Error creating migrate instance:", err)
		os.Exit(1)
	}
	m.Steps(2)

	switch os.Args[1] {
	case "up":
		if err := m.Up(); err != nil {
			log.Fatal(err)
		}
	case "down":
		if err := m.Down(); err != nil {
			log.Fatal(err)
		}
	default:
		fmt.Println("Invalid migration direction. Use 'up' or 'down'")
		os.Exit(1)
	}

	fmt.Println("running migration")
}
