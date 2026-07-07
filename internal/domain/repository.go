package domain

import "context"

// RecipeRepository is the persistence port for recipes, implemented by the
// infrastructure layer (e.g. MySQL) and consumed by use cases.
type RecipeRepository interface {
	// Search returns recipe summaries (no ingredients/steps) matching the
	// filter, plus the total number of matches for pagination.
	Search(ctx context.Context, filter RecipeFilter) ([]Recipe, int64, error)
	// GetByID returns the full recipe including ingredients and steps.
	GetByID(ctx context.Context, id int64) (*Recipe, error)
	// Create persists a recipe with its ingredients and steps atomically,
	// returning the new ID.
	Create(ctx context.Context, r *Recipe) (int64, error)
	// Update replaces the recipe's fields, ingredients and steps atomically.
	Update(ctx context.Context, r *Recipe) error
	// Delete removes the recipe and its associations.
	Delete(ctx context.Context, id int64) error
	// ListCuisines returns the distinct cuisines available.
	ListCuisines(ctx context.Context) ([]string, error)
	// ListIngredients returns ingredient names, optionally filtered by a
	// case-insensitive substring query.
	ListIngredients(ctx context.Context, query string) ([]string, error)
}
