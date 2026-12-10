package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"sagala-be/internal/platform/config"
	"sagala-be/internal/platform/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	files, err := filepath.Glob("migrations/*.up.sql")
	if err != nil {
		log.Fatal(err)
	}
	sort.Strings(files)

	for _, file := range files {
		sql, err := os.ReadFile(file)
		if err != nil {
			log.Fatal(err)
		}

		if strings.TrimSpace(string(sql)) == "" {
			continue
		}
		if err := db.Exec(string(sql)).Error; err != nil {
			log.Fatalf("migration %s failed: %v", file, err)
		}
		fmt.Printf("applied %s\n", file)
	}
}
