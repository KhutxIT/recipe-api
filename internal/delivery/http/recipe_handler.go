package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/godgroup/recipe-api/internal/domain"
	"github.com/godgroup/recipe-api/internal/usecase"
)

// RecipeHandler exposes the public read endpoints and admin CRUD.
type RecipeHandler struct {
	recipes *usecase.RecipeUsecase
}

func NewRecipeHandler(recipes *usecase.RecipeUsecase) *RecipeHandler {
	return &RecipeHandler{recipes: recipes}
}

// Search handles GET /api/v1/recipes.
func (h *RecipeHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.RecipeFilter{
		Query:   q.Get("q"),
		Cuisine: q.Get("cuisine"),
	}
	if raw := q.Get("ingredient"); raw != "" {
		filter.Ingredients = strings.Split(raw, ",")
	}
	filter.Page, _ = strconv.Atoi(q.Get("page"))
	filter.Limit, _ = strconv.Atoi(q.Get("limit"))

	recipes, meta, err := h.recipes.Search(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, toSummaries(recipes), meta)
}

// GetByID handles GET /api/v1/recipes/{id}.
func (h *RecipeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	recipe, err := h.recipes.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, toDetail(recipe))
}

// ListCuisines handles GET /api/v1/cuisines.
func (h *RecipeHandler) ListCuisines(w http.ResponseWriter, r *http.Request) {
	cuisines, err := h.recipes.ListCuisines(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, cuisines)
}

// ListIngredients handles GET /api/v1/ingredients.
func (h *RecipeHandler) ListIngredients(w http.ResponseWriter, r *http.Request) {
	names, err := h.recipes.ListIngredients(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, names)
}

// Create handles POST /api/v1/admin/recipes.
func (h *RecipeHandler) Create(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRecipe(r)
	if err != nil {
		writeError(w, err)
		return
	}
	created, err := h.recipes.Create(r.Context(), req.toDomain())
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, toDetail(created))
}

// Update handles PUT /api/v1/admin/recipes/{id}.
func (h *RecipeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	req, err := decodeRecipe(r)
	if err != nil {
		writeError(w, err)
		return
	}
	recipe := req.toDomain()
	recipe.ID = id

	updated, err := h.recipes.Update(r.Context(), recipe)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, toDetail(updated))
}

// Delete handles DELETE /api/v1/admin/recipes/{id}.
func (h *RecipeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.recipes.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%w: id must be a positive integer", domain.ErrValidation)
	}
	return id, nil
}

func decodeRecipe(r *http.Request) (*recipeRequest, error) {
	var req recipeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("%w: invalid JSON body", domain.ErrValidation)
	}
	return &req, nil
}
