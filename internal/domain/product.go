package domain

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Brand    string    `json:"brand"`
	Category string    `json:"category"`
	BarCode  string    `json:"bar_code"`
	Energy
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

type FoodCandidate struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

func (p *Product) CalculateForWeight(weight int) *MealItem {
	return &MealItem{
		ID:           uuid.New(),
		Name:         p.Name,
		Weight:       weight,
		KCal:         p.KCal * weight / 100,
		Fat:          p.Fat * float64(weight) / 100,
		Protein:      p.Protein * float64(weight) / 100,
		Carbohydrate: p.Carbohydrate * float64(weight) / 100,
	}
}
