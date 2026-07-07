package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/godgroup/recipe-api/internal/domain"
)

// RecipeRepository implements domain.RecipeRepository backed by MySQL.
type RecipeRepository struct {
	db *sqlx.DB
}

func NewRecipeRepository(db *sqlx.DB) *RecipeRepository {
	return &RecipeRepository{db: db}
}

// buildSearchWhere translates the filter into a WHERE clause and args.
func buildSearchWhere(f domain.RecipeFilter) (string, []any) {
	conds := []string{"1=1"}
	args := []any{}

	if f.Query != "" {
		conds = append(conds, "(r.title LIKE ? OR r.description LIKE ?)")
		like := "%" + f.Query + "%"
		args = append(args, like, like)
	}
	if f.Cuisine != "" {
		conds = append(conds, "LOWER(r.cuisine) = LOWER(?)")
		args = append(args, f.Cuisine)
	}
	if len(f.Ingredients) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("LOWER(?),", len(f.Ingredients)), ",")
		conds = append(conds, fmt.Sprintf(`r.id IN (
			SELECT ri.recipe_id FROM recipe_ingredients ri
			JOIN ingredients i ON i.id = ri.ingredient_id
			WHERE LOWER(i.name) IN (%s))`, placeholders))
		for _, ing := range f.Ingredients {
			args = append(args, ing)
		}
	}
	return strings.Join(conds, " AND "), args
}

func (r *RecipeRepository) Search(ctx context.Context, f domain.RecipeFilter) ([]domain.Recipe, int64, error) {
	where, args := buildSearchWhere(f)

	var total int64
	countQuery := "SELECT COUNT(*) FROM recipes r WHERE " + where
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("count recipes: %w", err)
	}

	recipes := []domain.Recipe{}
	listQuery := `SELECT r.id, r.title, r.description, r.cuisine, r.photo_url, r.created_at, r.updated_at
		FROM recipes r WHERE ` + where + ` ORDER BY r.id DESC LIMIT ? OFFSET ?`
	listArgs := append(args, f.Limit, f.Offset())
	if err := r.db.SelectContext(ctx, &recipes, listQuery, listArgs...); err != nil {
		return nil, 0, fmt.Errorf("search recipes: %w", err)
	}
	return recipes, total, nil
}

func (r *RecipeRepository) GetByID(ctx context.Context, id int64) (*domain.Recipe, error) {
	var recipe domain.Recipe
	err := r.db.GetContext(ctx, &recipe,
		`SELECT id, title, description, cuisine, photo_url, created_at, updated_at
		 FROM recipes WHERE id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get recipe: %w", err)
	}

	if err := r.db.SelectContext(ctx, &recipe.Ingredients,
		`SELECT i.id, i.name, ri.quantity
		 FROM recipe_ingredients ri
		 JOIN ingredients i ON i.id = ri.ingredient_id
		 WHERE ri.recipe_id = ? ORDER BY i.name`, id); err != nil {
		return nil, fmt.Errorf("get recipe ingredients: %w", err)
	}

	if err := r.db.SelectContext(ctx, &recipe.Steps,
		`SELECT step_no, instruction FROM recipe_steps
		 WHERE recipe_id = ? ORDER BY step_no`, id); err != nil {
		return nil, fmt.Errorf("get recipe steps: %w", err)
	}
	return &recipe, nil
}

func (r *RecipeRepository) Create(ctx context.Context, recipe *domain.Recipe) (int64, error) {
	var newID int64
	err := r.inTx(ctx, func(tx *sqlx.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO recipes (title, description, cuisine, photo_url) VALUES (?, ?, ?, ?)`,
			recipe.Title, recipe.Description, recipe.Cuisine, recipe.PhotoURL)
		if err != nil {
			return fmt.Errorf("insert recipe: %w", err)
		}
		newID, err = res.LastInsertId()
		if err != nil {
			return fmt.Errorf("recipe id: %w", err)
		}
		return insertAssociations(ctx, tx, newID, recipe.Ingredients, recipe.Steps)
	})
	if err != nil {
		return 0, err
	}
	return newID, nil
}

func (r *RecipeRepository) Update(ctx context.Context, recipe *domain.Recipe) error {
	return r.inTx(ctx, func(tx *sqlx.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE recipes SET title = ?, description = ?, cuisine = ?, photo_url = ? WHERE id = ?`,
			recipe.Title, recipe.Description, recipe.Cuisine, recipe.PhotoURL, recipe.ID)
		if err != nil {
			return fmt.Errorf("update recipe: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("rows affected: %w", err)
		}
		if affected == 0 {
			// UPDATE with identical values also reports 0; distinguish
			// a real miss from a no-op update.
			var exists int
			if err := tx.GetContext(ctx, &exists, `SELECT 1 FROM recipes WHERE id = ?`, recipe.ID); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return domain.ErrNotFound
				}
				return fmt.Errorf("check recipe exists: %w", err)
			}
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM recipe_ingredients WHERE recipe_id = ?`, recipe.ID); err != nil {
			return fmt.Errorf("clear ingredients: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM recipe_steps WHERE recipe_id = ?`, recipe.ID); err != nil {
			return fmt.Errorf("clear steps: %w", err)
		}
		return insertAssociations(ctx, tx, recipe.ID, recipe.Ingredients, recipe.Steps)
	})
}

func (r *RecipeRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM recipes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete recipe: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *RecipeRepository) ListCuisines(ctx context.Context) ([]string, error) {
	cuisines := []string{}
	if err := r.db.SelectContext(ctx, &cuisines,
		`SELECT DISTINCT cuisine FROM recipes ORDER BY cuisine`); err != nil {
		return nil, fmt.Errorf("list cuisines: %w", err)
	}
	return cuisines, nil
}

func (r *RecipeRepository) ListIngredients(ctx context.Context, query string) ([]string, error) {
	names := []string{}
	q := `SELECT name FROM ingredients`
	args := []any{}
	if query != "" {
		q += ` WHERE name LIKE ?`
		args = append(args, "%"+query+"%")
	}
	q += ` ORDER BY name`
	if err := r.db.SelectContext(ctx, &names, q, args...); err != nil {
		return nil, fmt.Errorf("list ingredients: %w", err)
	}
	return names, nil
}

// insertAssociations writes the recipe's ingredients (upserting the shared
// ingredients table) and steps. Must run inside a transaction.
func insertAssociations(ctx context.Context, tx *sqlx.Tx, recipeID int64, ingredients []domain.Ingredient, steps []domain.Step) error {
	for _, ing := range ingredients {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO ingredients (name) VALUES (?)
			 ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)`, ing.Name)
		if err != nil {
			return fmt.Errorf("upsert ingredient %q: %w", ing.Name, err)
		}
		ingID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("ingredient id: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO recipe_ingredients (recipe_id, ingredient_id, quantity) VALUES (?, ?, ?)
			 ON DUPLICATE KEY UPDATE quantity = VALUES(quantity)`,
			recipeID, ingID, ing.Quantity); err != nil {
			return fmt.Errorf("link ingredient %q: %w", ing.Name, err)
		}
	}
	for _, st := range steps {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO recipe_steps (recipe_id, step_no, instruction) VALUES (?, ?, ?)`,
			recipeID, st.StepNo, st.Instruction); err != nil {
			return fmt.Errorf("insert step %d: %w", st.StepNo, err)
		}
	}
	return nil
}

// inTx runs fn inside a transaction, committing on success and rolling back
// on error or panic.
func (r *RecipeRepository) inTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
