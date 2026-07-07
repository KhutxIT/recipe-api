package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/godgroup/recipe-api/internal/auth"
	"github.com/godgroup/recipe-api/internal/domain"
	"github.com/godgroup/recipe-api/internal/usecase"
)

// --- mocks (same hand-rolled style as the usecase tests) ---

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
func (m *mockRecipeRepo) Update(ctx context.Context, r *domain.Recipe) error { return m.updateFn(ctx, r) }
func (m *mockRecipeRepo) Delete(ctx context.Context, id int64) error         { return m.deleteFn(ctx, id) }
func (m *mockRecipeRepo) ListCuisines(ctx context.Context) ([]string, error) {
	return m.listCuisinesFn(ctx)
}
func (m *mockRecipeRepo) ListIngredients(ctx context.Context, q string) ([]string, error) {
	return m.listIngredientsFn(ctx, q)
}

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

// newTestServer builds the full router backed by the given mocks.
func newTestServer(t *testing.T, recipeRepo domain.RecipeRepository, adminRepo domain.AdminRepository) (*httptest.Server, *auth.TokenManager) {
	t.Helper()
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	router := NewRouter(
		usecase.NewRecipeUsecase(recipeRepo),
		usecase.NewAuthUsecase(adminRepo, tokens),
		tokens,
	)
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return srv, tokens
}

func sampleRecipe() *domain.Recipe {
	return &domain.Recipe{
		ID:          1,
		Title:       "Spaghetti Carbonara",
		Description: "Classic Roman pasta",
		Cuisine:     "Italian",
		PhotoURL:    "https://example.com/carbonara.jpg",
		Ingredients: []domain.Ingredient{{ID: 1, Name: "spaghetti", Quantity: "400g"}},
		Steps:       []domain.Step{{StepNo: 1, Instruction: "Boil pasta"}},
	}
}

func decodeBody(t *testing.T, res *http.Response) map[string]any {
	t.Helper()
	defer res.Body.Close()
	var body map[string]any
	require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
	return body
}

// --- public endpoints ---

func TestSearchEndpoint(t *testing.T) {
	repo := &mockRecipeRepo{
		searchFn: func(_ context.Context, f domain.RecipeFilter) ([]domain.Recipe, int64, error) {
			assert.Equal(t, "pasta", f.Query)
			assert.Equal(t, "Italian", f.Cuisine)
			assert.Equal(t, []string{"tomato", "basil"}, f.Ingredients)
			assert.Equal(t, 2, f.Page)
			assert.Equal(t, 5, f.Limit)
			return []domain.Recipe{*sampleRecipe()}, 11, nil
		},
	}
	srv, _ := newTestServer(t, repo, &mockAdminRepo{})

	res, err := http.Get(srv.URL + "/api/v1/recipes?q=pasta&cuisine=Italian&ingredient=tomato,basil&page=2&limit=5")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	body := decodeBody(t, res)
	meta := body["meta"].(map[string]any)
	assert.Equal(t, float64(11), meta["total"])
	assert.Equal(t, float64(2), meta["page"])
	data := body["data"].([]any)
	require.Len(t, data, 1)
	assert.Equal(t, "Spaghetti Carbonara", data[0].(map[string]any)["title"])
}

func TestGetByIDEndpoint(t *testing.T) {
	repo := &mockRecipeRepo{
		getByIDFn: func(_ context.Context, id int64) (*domain.Recipe, error) {
			assert.Equal(t, int64(1), id)
			return sampleRecipe(), nil
		},
	}
	srv, _ := newTestServer(t, repo, &mockAdminRepo{})

	res, err := http.Get(srv.URL + "/api/v1/recipes/1")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	data := decodeBody(t, res)["data"].(map[string]any)
	assert.Equal(t, "Spaghetti Carbonara", data["title"])
	assert.Len(t, data["ingredients"], 1)
	assert.Len(t, data["steps"], 1)
}

func TestGetByIDEndpoint_NotFound(t *testing.T) {
	repo := &mockRecipeRepo{
		getByIDFn: func(_ context.Context, _ int64) (*domain.Recipe, error) {
			return nil, domain.ErrNotFound
		},
	}
	srv, _ := newTestServer(t, repo, &mockAdminRepo{})

	res, err := http.Get(srv.URL + "/api/v1/recipes/999")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)

	errBody := decodeBody(t, res)["error"].(map[string]any)
	assert.Equal(t, "not_found", errBody["code"])
}

func TestGetByIDEndpoint_BadID(t *testing.T) {
	srv, _ := newTestServer(t, &mockRecipeRepo{}, &mockAdminRepo{})

	res, err := http.Get(srv.URL + "/api/v1/recipes/abc")
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestListCuisinesEndpoint(t *testing.T) {
	repo := &mockRecipeRepo{
		listCuisinesFn: func(_ context.Context) ([]string, error) {
			return []string{"Italian", "Thai"}, nil
		},
	}
	srv, _ := newTestServer(t, repo, &mockAdminRepo{})

	res, err := http.Get(srv.URL + "/api/v1/cuisines")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Len(t, decodeBody(t, res)["data"], 2)
}

// --- auth + admin endpoints ---

func TestLoginEndpoint_IssuesUsableToken(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("s3cret"), bcrypt.MinCost)
	require.NoError(t, err)
	adminRepo := &mockAdminRepo{
		getByUsernameFn: func(_ context.Context, _ string) (*domain.AdminUser, error) {
			return &domain.AdminUser{ID: 1, Username: "admin", PasswordHash: string(hash)}, nil
		},
	}
	recipeRepo := &mockRecipeRepo{
		deleteFn: func(_ context.Context, id int64) error {
			assert.Equal(t, int64(5), id)
			return nil
		},
	}
	srv, _ := newTestServer(t, recipeRepo, adminRepo)

	// Login.
	res, err := http.Post(srv.URL+"/api/v1/admin/login", "application/json",
		strings.NewReader(`{"username":"admin","password":"s3cret"}`))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	var login loginResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&login))
	res.Body.Close()
	require.NotEmpty(t, login.AccessToken)
	assert.Equal(t, "Bearer", login.TokenType)

	// Use the token on a protected route.
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/admin/recipes/5", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	res2, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	res2.Body.Close()
	assert.Equal(t, http.StatusNoContent, res2.StatusCode)
}

func TestLoginEndpoint_WrongPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("s3cret"), bcrypt.MinCost)
	require.NoError(t, err)
	adminRepo := &mockAdminRepo{
		getByUsernameFn: func(_ context.Context, _ string) (*domain.AdminUser, error) {
			return &domain.AdminUser{ID: 1, Username: "admin", PasswordHash: string(hash)}, nil
		},
	}
	srv, _ := newTestServer(t, &mockRecipeRepo{}, adminRepo)

	res, err := http.Post(srv.URL+"/api/v1/admin/login", "application/json",
		strings.NewReader(`{"username":"admin","password":"nope"}`))
	require.NoError(t, err)
	res.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestAdminRoutes_RequireToken(t *testing.T) {
	srv, _ := newTestServer(t, &mockRecipeRepo{}, &mockAdminRepo{})

	// No token.
	res, err := http.Post(srv.URL+"/api/v1/admin/recipes", "application/json",
		strings.NewReader(`{}`))
	require.NoError(t, err)
	res.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)

	// Garbage token.
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/admin/recipes/1", nil)
	req.Header.Set("Authorization", "Bearer not-a-jwt")
	res2, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	res2.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, res2.StatusCode)

	// Expired token.
	expired, err := auth.NewTokenManager("test-secret", -time.Minute).Generate(1, "admin")
	require.NoError(t, err)
	req3, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/admin/recipes/1", nil)
	req3.Header.Set("Authorization", "Bearer "+expired)
	res3, err := http.DefaultClient.Do(req3)
	require.NoError(t, err)
	res3.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, res3.StatusCode)
}

func TestCreateEndpoint(t *testing.T) {
	created := sampleRecipe()
	repo := &mockRecipeRepo{
		createFn: func(_ context.Context, r *domain.Recipe) (int64, error) {
			assert.Equal(t, "Spaghetti Carbonara", r.Title)
			require.Len(t, r.Steps, 1)
			assert.Equal(t, 1, r.Steps[0].StepNo)
			return 1, nil
		},
		getByIDFn: func(_ context.Context, _ int64) (*domain.Recipe, error) {
			return created, nil
		},
	}
	srv, tokens := newTestServer(t, repo, &mockAdminRepo{})
	token, err := tokens.Generate(1, "admin")
	require.NoError(t, err)

	payload := `{
		"title": "Spaghetti Carbonara",
		"description": "Classic Roman pasta",
		"cuisine": "Italian",
		"photo_url": "https://example.com/carbonara.jpg",
		"ingredients": [{"name": "spaghetti", "quantity": "400g"}],
		"steps": ["Boil pasta"]
	}`
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/admin/recipes", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)
	data := decodeBody(t, res)["data"].(map[string]any)
	assert.Equal(t, float64(1), data["id"])
}

func TestCreateEndpoint_ValidationError(t *testing.T) {
	srv, tokens := newTestServer(t, &mockRecipeRepo{}, &mockAdminRepo{})
	token, err := tokens.Generate(1, "admin")
	require.NoError(t, err)

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/admin/recipes",
		strings.NewReader(`{"title":""}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	errBody := decodeBody(t, res)["error"].(map[string]any)
	assert.Equal(t, "validation_error", errBody["code"])
}
