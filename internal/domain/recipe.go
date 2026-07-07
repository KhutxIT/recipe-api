package domain

import "time"

// Recipe is the aggregate root: a dish with its ingredients and ordered steps.
type Recipe struct {
	ID          int64        `db:"id"`
	Title       string       `db:"title"`
	Description string       `db:"description"`
	Cuisine     string       `db:"cuisine"`
	PhotoURL    string       `db:"photo_url"`
	CreatedAt   time.Time    `db:"created_at"`
	UpdatedAt   time.Time    `db:"updated_at"`
	Ingredients []Ingredient `db:"-"`
	Steps       []Step       `db:"-"`
}

// Ingredient is a named ingredient with the quantity used in a given recipe.
type Ingredient struct {
	ID       int64  `db:"id"`
	Name     string `db:"name"`
	Quantity string `db:"quantity"`
}

// Step is one instruction in a recipe, ordered by StepNo starting at 1.
type Step struct {
	StepNo      int    `db:"step_no"`
	Instruction string `db:"instruction"`
}

// RecipeFilter captures search criteria; zero values mean "no filter".
// All criteria combine with AND; Ingredients matches recipes containing
// at least one of the given ingredient names.
type RecipeFilter struct {
	Query       string
	Cuisine     string
	Ingredients []string
	Page        int
	Limit       int
}

// Offset returns the SQL offset for the filter's page/limit.
func (f RecipeFilter) Offset() int {
	return (f.Page - 1) * f.Limit
}

// Pagination describes the page of results returned by a search.
type Pagination struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}
