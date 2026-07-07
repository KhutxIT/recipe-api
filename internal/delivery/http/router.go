package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/godgroup/recipe-api/internal/auth"
	"github.com/godgroup/recipe-api/internal/usecase"
)

// NewRouter wires all routes: public reads, login, and JWT-guarded admin CRUD.
func NewRouter(recipes *usecase.RecipeUsecase, authUC *usecase.AuthUsecase, tokens *auth.TokenManager) http.Handler {
	recipeHandler := NewRecipeHandler(recipes)
	authHandler := NewAuthHandler(authUC)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Public read endpoints.
		r.Get("/recipes", recipeHandler.Search)
		r.Get("/recipes/{id}", recipeHandler.GetByID)
		r.Get("/cuisines", recipeHandler.ListCuisines)
		r.Get("/ingredients", recipeHandler.ListIngredients)

		r.Route("/admin", func(r chi.Router) {
			r.Post("/login", authHandler.Login)

			// JWT-protected admin CRUD.
			r.Group(func(r chi.Router) {
				r.Use(jwtAuth(tokens))
				r.Post("/recipes", recipeHandler.Create)
				r.Put("/recipes/{id}", recipeHandler.Update)
				r.Delete("/recipes/{id}", recipeHandler.Delete)
			})
		})
	})

	return r
}
