package main

import (
	"context"
	"database/sql"
	"fmt"
	"lifeos/internal/adapter/llm"
	"lifeos/internal/repository"
	"lifeos/internal/service"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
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

	products := repository.NewProductRepository(Client)
	meals := repository.NewMealRepository(Client)
	serv := service.NewMealService(parseClient, products, meals)

	meal, err := serv.LogMeal(ctx, uuid.New(), "Съел творожек 60 грамм и грудку куриную 200 грамм")
	if err != nil {
		log.Fatalf("Ошибка: %v", err)
	}
	fmt.Printf("%+v\n", meal)

}
