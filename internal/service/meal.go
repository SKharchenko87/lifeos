package service

import (
	"context"
	"fmt"
	"lifeos/internal/domain"
	"time"

	"github.com/google/uuid"
)

type MealParser interface {
	Parse(ctx context.Context, text string) ([]domain.FoodCandidate, error)
}

type ProductSearcher interface {
	SearchBestMatch(ctx context.Context, text string) (*domain.Product, error)
	Create(ctx context.Context, product *domain.Product) error
}

type MealSaver interface {
	Create(ctx context.Context, meal *domain.MealLog) error
}

type MealService struct {
	parser   MealParser
	products ProductSearcher
	meals    MealSaver
}

func NewMealService(parser MealParser, products ProductSearcher, meals MealSaver) *MealService {
	return &MealService{parser: parser, products: products, meals: meals}
}

func (ms *MealService) LogMeal(ctx context.Context, userID uuid.UUID, text string) (*domain.MealLog, error) {
	FoodCandidates, err := ms.parser.Parse(ctx, text)
	if err != nil {
		return nil, err
	}
	items := make([]domain.MealItem, 0, len(FoodCandidates))
	for _, fc := range FoodCandidates {
		product, err := ms.products.SearchBestMatch(ctx, fc.Name)
		if err != nil {
			return nil, err
		}
		if product == nil {
			// ToDo вызвов внешнего сервиса
			return nil, fmt.Errorf("Продукт не найден: %v", fc.Name)
		}

		items = append(items, *product.CalculateForWeight(fc.Weight))
	}

	mealLog := &domain.MealLog{
		ID:        uuid.New(),
		UserID:    userID,
		CreatedAt: time.Now(),
		Text:      text,
		Items:     items,
	}
	mealLog.CalculateTotalEnergy()

	err = ms.meals.Create(ctx, mealLog)
	if err != nil {
		return nil, err
	}

	return mealLog, nil
}
