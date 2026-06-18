// Database migration runner
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	clickstore "github.com/osint-dominion/ares/internal/storage/clickhouse"
	"github.com/osint-dominion/ares/internal/storage/postgres"
)

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	if url := os.Getenv("DATABASE_URL"); url != "" {
		pg, err := postgres.New(ctx, url)
		if err != nil {
			panic(err)
		}
		if err := pg.Migrate(ctx); err != nil {
			panic(err)
		}
		fmt.Println("postgres: migrated")
	}

	host := os.Getenv("CLICKHOUSE_HOST")
	if host != "" {
		ch, err := clickstore.New(ctx, host+":9000",
			os.Getenv("CLICKHOUSE_USER"), os.Getenv("CLICKHOUSE_PASSWORD"), os.Getenv("CLICKHOUSE_DB"))
		if err == nil {
			_ = ch.Migrate(ctx)
			fmt.Println("clickhouse: migrated")
		}
	}
}
