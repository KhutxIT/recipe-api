package usecase

import (
	"context"

	"github.com/godgroup/recipe-api/internal/domain"
)

// mockRecipeRepo is a hand-rolled mock of domain.RecipeRepository; each
// behavior is overridable per test via the function fields.
type mockRecipeRepo struct {
	searchFn          func(ctx context.Context, f domain.RecipeFilter) ([]domain.Recipe, int64, error)
	getByIDFn         func(ctx context.Context, id int64) (*domain.Recipe, error)
	createFn          func(ctx context.Context, r *domain.Recipe) (int64, error)
	updateFn          func(ctx context.Context, r *domain.Recipe) error
	deleteFn          func(ctx context.Context, id int64) error
	listCuisinesFn    func(ctx context.Context) ([]string, error)
	listIngredientsFn func(ctx context.Context, q string) ([]string, error)
}

func (m *mockRecipeRepo) Search(ctx context.Context, f domain.RecipeFilter) ([]domain.Recipe, int64, error) {
	return m.searchFn(ctx, f)
}
func (m *mockRecipeRepo) GetByID(ctx context.Context, id int64) (*domain.Recipe, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockRecipeRepo) Create(ctx context.Context, r *domain.Recipe) (int64, error) {
	return m.createFn(ctx, r)
}
func (m *mockRecipeRepo) Update(ctx context.Context, r *domain.Recipe) error {
	return m.updateFn(ctx, r)
}
func (m *mockRecipeRepo) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}
func (m *mockRecipeRepo) ListCuisines(ctx context.Context) ([]string, error) {
	return m.listCuisinesFn(ctx)
}
func (m *mockRecipeRepo) ListIngredients(ctx context.Context, q string) ([]string, error) {
	return m.listIngredientsFn(ctx, q)
}

// mockAdminRepo is a hand-rolled mock of domain.AdminRepository.
type mockAdminRepo struct {
	getByUsernameFn func(ctx context.Context, username string) (*domain.AdminUser, error)
	createFn        func(ctx context.Context, u *domain.AdminUser) error
}

func (m *mockAdminRepo) GetByUsername(ctx context.Context, username string) (*domain.AdminUser, error) {
	return m.getByUsernameFn(ctx, username)
}
func (m *mockAdminRepo) Create(ctx context.Context, u *domain.AdminUser) error {
	return m.createFn(ctx, u)
}
