package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/godgroup/recipe-api/internal/domain"
)

func TestSearch_NormalizesFilter(t *testing.T) {
	var got domain.RecipeFilter
	repo := &mockRecipeRepo{
		searchFn: func(_ context.Context, f domain.RecipeFilter) ([]domain.Recipe, int64, error) {
			got = f
			return []domain.Recipe{{ID: 1, Title: "Pho"}}, 1, nil
		},
	}
	u := NewRecipeUsecase(repo)

	_, page, err := u.Search(context.Background(), domain.RecipeFilter{
		Query:       "  pho  ",
		Cuisine:     " Vietnamese ",
		Ingredients: []string{" beef ", "", "  "},
		Page:        0,
		Limit:       0,
	})
	require.NoError(t, err)

	assert.Equal(t, "pho", got.Query)
	assert.Equal(t, "Vietnamese", got.Cuisine)
	assert.Equal(t, []string{"beef"}, got.Ingredients)
	assert.Equal(t, 1, got.Page)
	assert.Equal(t, defaultLimit, got.Limit)
	assert.Equal(t, domain.Pagination{Page: 1, Limit: defaultLimit, Total: 1}, page)
}

func TestSearch_CapsLimit(t *testing.T) {
	repo := &mockRecipeRepo{
		searchFn: func(_ context.Context, f domain.RecipeFilter) ([]domain.Recipe, int64, error) {
			assert.Equal(t, maxLimit, f.Limit)
			return nil, 0, nil
		},
	}
	u := NewRecipeUsecase(repo)

	_, _, err := u.Search(context.Background(), domain.RecipeFilter{Limit: 5000})
	require.NoError(t, err)
}

func TestGetByID_InvalidID(t *testing.T) {
	u := NewRecipeUsecase(&mockRecipeRepo{})
	_, err := u.GetByID(context.Background(), 0)
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &mockRecipeRepo{
		getByIDFn: func(_ context.Context, _ int64) (*domain.Recipe, error) {
			return nil, domain.ErrNotFound
		},
	}
	u := NewRecipeUsecase(repo)
	_, err := u.GetByID(context.Background(), 99)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func validRecipe() *domain.Recipe {
	return &domain.Recipe{
		Title:       "Pad Thai",
		Cuisine:     "Thai",
		Description: "Stir-fried noodles",
		Ingredients: []domain.Ingredient{{Name: "rice noodles", Quantity: "200g"}},
		Steps:       []domain.Step{{Instruction: "Soak noodles"}, {Instruction: "Stir fry"}},
	}
}

func TestCreate_Valid(t *testing.T) {
	created := validRecipe()
	repo := &mockRecipeRepo{
		createFn: func(_ context.Context, r *domain.Recipe) (int64, error) {
			// Steps must be renumbered sequentially before hitting the repo.
			require.Equal(t, 1, r.Steps[0].StepNo)
			require.Equal(t, 2, r.Steps[1].StepNo)
			return 42, nil
		},
		getByIDFn: func(_ context.Context, id int64) (*domain.Recipe, error) {
			assert.Equal(t, int64(42), id)
			created.ID = id
			return created, nil
		},
	}
	u := NewRecipeUsecase(repo)

	got, err := u.Create(context.Background(), validRecipe())
	require.NoError(t, err)
	assert.Equal(t, int64(42), got.ID)
}

func TestCreate_ValidationFailures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(r *domain.Recipe)
	}{
		{"missing title", func(r *domain.Recipe) { r.Title = "  " }},
		{"missing cuisine", func(r *domain.Recipe) { r.Cuisine = "" }},
		{"no ingredients", func(r *domain.Recipe) { r.Ingredients = nil }},
		{"no steps", func(r *domain.Recipe) { r.Steps = nil }},
		{"blank ingredient name", func(r *domain.Recipe) { r.Ingredients[0].Name = " " }},
		{"blank step", func(r *domain.Recipe) { r.Steps[0].Instruction = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := NewRecipeUsecase(&mockRecipeRepo{})
			r := validRecipe()
			tc.mutate(r)
			_, err := u.Create(context.Background(), r)
			assert.ErrorIs(t, err, domain.ErrValidation)
		})
	}
}

func TestCreate_DedupesIngredients(t *testing.T) {
	repo := &mockRecipeRepo{
		createFn: func(_ context.Context, r *domain.Recipe) (int64, error) {
			require.Len(t, r.Ingredients, 1)
			assert.Equal(t, "Basil", r.Ingredients[0].Name)
			return 1, nil
		},
		getByIDFn: func(_ context.Context, id int64) (*domain.Recipe, error) {
			return &domain.Recipe{ID: id}, nil
		},
	}
	u := NewRecipeUsecase(repo)

	r := validRecipe()
	r.Ingredients = []domain.Ingredient{
		{Name: "Basil", Quantity: "1 bunch"},
		{Name: " basil ", Quantity: "2 bunches"},
	}
	_, err := u.Create(context.Background(), r)
	require.NoError(t, err)
}

func TestUpdate_RequiresID(t *testing.T) {
	u := NewRecipeUsecase(&mockRecipeRepo{})
	_, err := u.Update(context.Background(), validRecipe()) // ID zero
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestDelete_PropagatesNotFound(t *testing.T) {
	repo := &mockRecipeRepo{
		deleteFn: func(_ context.Context, _ int64) error { return domain.ErrNotFound },
	}
	u := NewRecipeUsecase(repo)
	assert.ErrorIs(t, u.Delete(context.Background(), 7), domain.ErrNotFound)
}
