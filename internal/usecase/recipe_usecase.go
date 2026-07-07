package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/godgroup/recipe-api/internal/domain"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// RecipeUsecase implements the application logic around recipes.
type RecipeUsecase struct {
	recipes domain.RecipeRepository
}

func NewRecipeUsecase(recipes domain.RecipeRepository) *RecipeUsecase {
	return &RecipeUsecase{recipes: recipes}
}

// Search normalizes the filter (defaults, bounds, trimming) and returns the
// matching page of recipes plus pagination info.
func (u *RecipeUsecase) Search(ctx context.Context, f domain.RecipeFilter) ([]domain.Recipe, domain.Pagination, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = defaultLimit
	}
	if f.Limit > maxLimit {
		f.Limit = maxLimit
	}
	f.Query = strings.TrimSpace(f.Query)
	f.Cuisine = strings.TrimSpace(f.Cuisine)

	cleaned := f.Ingredients[:0]
	for _, ing := range f.Ingredients {
		if ing = strings.TrimSpace(ing); ing != "" {
			cleaned = append(cleaned, ing)
		}
	}
	f.Ingredients = cleaned

	recipes, total, err := u.recipes.Search(ctx, f)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	return recipes, domain.Pagination{Page: f.Page, Limit: f.Limit, Total: total}, nil
}

func (u *RecipeUsecase) GetByID(ctx context.Context, id int64) (*domain.Recipe, error) {
	if id < 1 {
		return nil, fmt.Errorf("%w: id must be positive", domain.ErrValidation)
	}
	return u.recipes.GetByID(ctx, id)
}

func (u *RecipeUsecase) Create(ctx context.Context, r *domain.Recipe) (*domain.Recipe, error) {
	if err := validateRecipe(r); err != nil {
		return nil, err
	}
	id, err := u.recipes.Create(ctx, r)
	if err != nil {
		return nil, err
	}
	return u.recipes.GetByID(ctx, id)
}

func (u *RecipeUsecase) Update(ctx context.Context, r *domain.Recipe) (*domain.Recipe, error) {
	if r.ID < 1 {
		return nil, fmt.Errorf("%w: id must be positive", domain.ErrValidation)
	}
	if err := validateRecipe(r); err != nil {
		return nil, err
	}
	if err := u.recipes.Update(ctx, r); err != nil {
		return nil, err
	}
	return u.recipes.GetByID(ctx, r.ID)
}

func (u *RecipeUsecase) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return fmt.Errorf("%w: id must be positive", domain.ErrValidation)
	}
	return u.recipes.Delete(ctx, id)
}

func (u *RecipeUsecase) ListCuisines(ctx context.Context) ([]string, error) {
	return u.recipes.ListCuisines(ctx)
}

func (u *RecipeUsecase) ListIngredients(ctx context.Context, query string) ([]string, error) {
	return u.recipes.ListIngredients(ctx, strings.TrimSpace(query))
}

// validateRecipe enforces invariants shared by create and update. It also
// normalizes: trims strings, dedupes ingredients by name (case-insensitive)
// and renumbers steps sequentially from 1.
func validateRecipe(r *domain.Recipe) error {
	r.Title = strings.TrimSpace(r.Title)
	r.Cuisine = strings.TrimSpace(r.Cuisine)
	r.Description = strings.TrimSpace(r.Description)

	if r.Title == "" {
		return fmt.Errorf("%w: title is required", domain.ErrValidation)
	}
	if r.Cuisine == "" {
		return fmt.Errorf("%w: cuisine is required", domain.ErrValidation)
	}
	if len(r.Ingredients) == 0 {
		return fmt.Errorf("%w: at least one ingredient is required", domain.ErrValidation)
	}
	if len(r.Steps) == 0 {
		return fmt.Errorf("%w: at least one step is required", domain.ErrValidation)
	}

	seen := make(map[string]bool, len(r.Ingredients))
	deduped := r.Ingredients[:0]
	for i := range r.Ingredients {
		name := strings.TrimSpace(r.Ingredients[i].Name)
		if name == "" {
			return fmt.Errorf("%w: ingredient name is required", domain.ErrValidation)
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		r.Ingredients[i].Name = name
		deduped = append(deduped, r.Ingredients[i])
	}
	r.Ingredients = deduped

	for i := range r.Steps {
		instruction := strings.TrimSpace(r.Steps[i].Instruction)
		if instruction == "" {
			return fmt.Errorf("%w: step %d instruction is required", domain.ErrValidation, i+1)
		}
		r.Steps[i].Instruction = instruction
		r.Steps[i].StepNo = i + 1
	}
	return nil
}
