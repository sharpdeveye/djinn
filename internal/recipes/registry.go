// Package recipes provides a registry and executor for pre-built automation sequences.
package recipes

// Recipe defines a reusable automation sequence.
type Recipe struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"` // productivity, dev, media, system, browser, communication
	Steps       []Step   `json:"steps"`
	Args        []string `json:"args,omitempty"` // expected arguments
}

// Step is a single action within a recipe.
type Step struct {
	Action string `json:"action"` // "shell", "focus", "type", "key", "hotkey", "click", "wait", "notify"
	Value  string `json:"value"`  // action argument
	Delay  int    `json:"delay"`  // milliseconds to wait after this step
}

// Registry holds all registered recipes.
type Registry struct {
	recipes map[string]*Recipe
}

// NewRegistry creates a recipe registry and loads built-in recipes.
func NewRegistry() *Registry {
	r := &Registry{
		recipes: make(map[string]*Recipe),
	}
	r.loadBuiltins()
	return r
}

// Get returns a recipe by name.
func (r *Registry) Get(name string) (*Recipe, bool) {
	recipe, ok := r.recipes[name]
	return recipe, ok
}

// List returns all recipes.
func (r *Registry) List() []*Recipe {
	all := make([]*Recipe, 0, len(r.recipes))
	for _, recipe := range r.recipes {
		all = append(all, recipe)
	}
	return all
}

// ListByCategory returns recipes in a specific category.
func (r *Registry) ListByCategory(category string) []*Recipe {
	var result []*Recipe
	for _, recipe := range r.recipes {
		if recipe.Category == category {
			result = append(result, recipe)
		}
	}
	return result
}

// Categories returns all unique categories.
func (r *Registry) Categories() []string {
	seen := make(map[string]bool)
	var cats []string
	for _, recipe := range r.recipes {
		if !seen[recipe.Category] {
			seen[recipe.Category] = true
			cats = append(cats, recipe.Category)
		}
	}
	return cats
}

// Register adds a custom recipe.
func (r *Registry) Register(recipe *Recipe) {
	r.recipes[recipe.Name] = recipe
}

func (r *Registry) loadBuiltins() {
	builtins := getBuiltinRecipes()
	for i := range builtins {
		r.recipes[builtins[i].Name] = &builtins[i]
	}
}
