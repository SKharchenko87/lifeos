package main

import (
	"context"
	"database/sql"
	"fmt"
	"lifeos/internal/adapter/llm"
	"log"
	"net/http"
	"time"

	// "github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	var err error
	ctx := context.Background()
	Client, err := sql.Open("pgx", "postgres://lifeos:lifeos@localhost:15432/lifeos?sslmode=disable")
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	if err := Client.PingContext(ctx); err != nil {
		log.Fatalf("ping DB failed: %v", err)
	}
	defer Client.Close()

	hc := http.Client{Timeout: 30 * time.Second}

	parseClient := llm.NewClient("http://localhost:18080", "qwen2.5", &hc)
	fcs, err := parseClient.Parse(ctx, "На завтрак съел 200г творога 5%, два вареных яйца и выпил черный кофе без сахара")
	if err != nil {
		log.Fatalf("Ошибка парсинга %v", err)
	}
	for _, fc := range fcs {
		fmt.Printf("%+v\n", fc)
	}

}
