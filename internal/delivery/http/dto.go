package http

import (
	"time"

	"github.com/godgroup/recipe-api/internal/domain"
)

// --- Requests ---

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type recipeRequest struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Cuisine     string              `json:"cuisine"`
	PhotoURL    string              `json:"photo_url"`
	Ingredients []ingredientRequest `json:"ingredients"`
	Steps       []string            `json:"steps"`
}

type ingredientRequest struct {
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
}

func (r recipeRequest) toDomain() *domain.Recipe {
	recipe := &domain.Recipe{
		Title:       r.Title,
		Description: r.Description,
		Cuisine:     r.Cuisine,
		PhotoURL:    r.PhotoURL,
	}
	for _, ing := range r.Ingredients {
		recipe.Ingredients = append(recipe.Ingredients, domain.Ingredient{
			Name:     ing.Name,
			Quantity: ing.Quantity,
		})
	}
	for i, s := range r.Steps {
		recipe.Steps = append(recipe.Steps, domain.Step{StepNo: i + 1, Instruction: s})
	}
	return recipe
}

// --- Responses ---

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

// recipeSummary is the list-item shape (no ingredients/steps).
type recipeSummary struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Cuisine     string    `json:"cuisine"`
	PhotoURL    string    `json:"photo_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type recipeDetail struct {
	recipeSummary
	Ingredients []ingredientResponse `json:"ingredients"`
	Steps       []stepResponse       `json:"steps"`
}

type ingredientResponse struct {
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
}

type stepResponse struct {
	StepNo      int    `json:"step_no"`
	Instruction string `json:"instruction"`
}

func toSummary(r domain.Recipe) recipeSummary {
	return recipeSummary{
		ID:          r.ID,
		Title:       r.Title,
		Description: r.Description,
		Cuisine:     r.Cuisine,
		PhotoURL:    r.PhotoURL,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

func toSummaries(recipes []domain.Recipe) []recipeSummary {
	out := make([]recipeSummary, 0, len(recipes))
	for _, r := range recipes {
		out = append(out, toSummary(r))
	}
	return out
}

func toDetail(r *domain.Recipe) recipeDetail {
	d := recipeDetail{
		recipeSummary: toSummary(*r),
		Ingredients:   make([]ingredientResponse, 0, len(r.Ingredients)),
		Steps:         make([]stepResponse, 0, len(r.Steps)),
	}
	for _, ing := range r.Ingredients {
		d.Ingredients = append(d.Ingredients, ingredientResponse{Name: ing.Name, Quantity: ing.Quantity})
	}
	for _, st := range r.Steps {
		d.Steps = append(d.Steps, stepResponse{StepNo: st.StepNo, Instruction: st.Instruction})
	}
	return d
}
