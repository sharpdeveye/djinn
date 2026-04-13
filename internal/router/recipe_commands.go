package router

import (
	"fmt"
	"strings"

	"github.com/sharpdeveye/djinn/internal/plugin"
	"github.com/sharpdeveye/djinn/internal/recipes"
	"github.com/sharpdeveye/djinn/internal/scheduler"
	"github.com/sharpdeveye/djinn/internal/telegram"
)

// RegisterRecipeCommands registers recipe-related commands.
func RegisterRecipeCommands(r *Router, registry *recipes.Registry) {
	r.Register("recipes", handleListRecipes(registry), "List all recipes")
	r.Register("recipe", handleRunRecipe(registry), "Run a recipe")
}

func handleListRecipes(registry *recipes.Registry) HandlerFunc {
	return func(ctx *Context) error {
		// Optional: filter by category.
		if len(ctx.Args) > 0 {
			category := ctx.Args[0]
			byCategory := registry.ListByCategory(category)
			if len(byCategory) == 0 {
				return ctx.Reply("❌ No recipes in category: " + category)
			}
			return ctx.Reply(formatRecipeList(byCategory, category))
		}

		// Show categories with recipe counts.
		categories := registry.Categories()
		all := registry.List()

		var b strings.Builder
		b.WriteString(telegram.Bold("📋 Djinn Recipes") + fmt.Sprintf(" (%d total)\n\n", len(all)))

		for _, cat := range categories {
			count := len(registry.ListByCategory(cat))
			emoji := categoryEmoji(cat)
			b.WriteString(fmt.Sprintf("%s *%s* (%d)\n", emoji, cat, count))
		}

		b.WriteString("\nUse `/recipes <category>` to see recipes.\n")
		b.WriteString("Use `/recipe <name>` to run one.")

		return ctx.Reply(b.String())
	}
}

func handleRunRecipe(registry *recipes.Registry) HandlerFunc {
	return func(ctx *Context) error {
		if len(ctx.Args) == 0 {
			return ctx.Reply("⚠️ Usage: /recipe <name>")
		}

		name := ctx.Args[0]
		recipe, ok := registry.Get(name)
		if !ok {
			return ctx.Reply("❌ Recipe not found: " + name + "\n\nUse /recipes to see available recipes.")
		}

		ctx.SendTyping()
		_, _ = ctx.Client.SendMessage(ctx.ChatID,
			fmt.Sprintf("▶️ Running: *%s*\n_%s_", recipe.Name, recipe.Description),
			"Markdown")

		if err := recipes.Execute(recipe); err != nil {
			return err
		}

		return ctx.Reply(telegram.SuccessMessage("Recipe completed: " + recipe.Name))
	}
}

// RegisterSchedulerCommands registers scheduler commands.
func RegisterSchedulerCommands(r *Router, sched *scheduler.Scheduler) {
	r.Register("schedule", handleSchedule(sched), "Manage scheduled jobs")
}

func handleSchedule(sched *scheduler.Scheduler) HandlerFunc {
	return func(ctx *Context) error {
		if len(ctx.Args) == 0 {
			// List jobs.
			jobs := sched.ListJobs()
			if len(jobs) == 0 {
				return ctx.Reply("📅 No scheduled jobs.\n\nUse `/schedule add <name> <schedule> <recipe>`")
			}
			var b strings.Builder
			b.WriteString(telegram.Bold("📅 Scheduled Jobs") + "\n\n")
			for _, job := range jobs {
				status := "✅"
				if !job.Enabled {
					status = "⏸️"
				}
				b.WriteString(fmt.Sprintf("%s *%s* — %s → %s\n", status, job.Name, job.Schedule, job.Recipe))
			}
			return ctx.Reply(b.String())
		}

		switch ctx.Args[0] {
		case "add":
			if len(ctx.Args) < 4 {
				return ctx.Reply("⚠️ Usage: /schedule add <name> <schedule> <recipe>\n\n" +
					"Examples:\n" +
					"• `/schedule add morning \"daily 09:00\" git-status`\n" +
					"• `/schedule add backup \"every 1h\" disk-usage`")
			}
			sched.AddJob(&scheduler.Job{
				Name:     ctx.Args[1],
				Schedule: ctx.Args[2],
				Recipe:   ctx.Args[3],
				Enabled:  true,
			})
			return ctx.Reply(telegram.SuccessMessage("Job added: " + ctx.Args[1]))

		case "remove", "rm":
			if len(ctx.Args) < 2 {
				return ctx.Reply("⚠️ Usage: /schedule remove <name>")
			}
			if sched.RemoveJob(ctx.Args[1]) {
				return ctx.Reply(telegram.SuccessMessage("Job removed: " + ctx.Args[1]))
			}
			return ctx.Reply("❌ Job not found: " + ctx.Args[1])

		default:
			return ctx.Reply("⚠️ Unknown subcommand. Use: add, remove, or no args to list.")
		}
	}
}

// RegisterPluginCommands registers any loaded plugins as commands.
func RegisterPluginCommands(r *Router, loader *plugin.Loader) {
	for _, p := range loader.List() {
		p := p // closure capture
		r.Register(p.Command, func(ctx *Context) error {
			ctx.SendTyping()
			output, err := loader.Execute(p, ctx.RawArgs)
			if err != nil {
				return err
			}
			return ctx.Reply(telegram.CodeBlock(output))
		}, "Plugin: "+p.Description)
	}
}

func formatRecipeList(list []*recipes.Recipe, category string) string {
	emoji := categoryEmoji(category)
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%s %s (%d)\n\n", emoji, telegram.Bold(category), len(list)))
	for _, r := range list {
		b.WriteString(fmt.Sprintf("• `%s` — %s\n", r.Name, r.Description))
	}
	b.WriteString("\nUse `/recipe <name>` to run.")
	return b.String()
}

func categoryEmoji(cat string) string {
	switch cat {
	case "system":
		return "🔧"
	case "dev":
		return "💻"
	case "media":
		return "🎵"
	case "browser":
		return "🌐"
	case "communication":
		return "💬"
	case "productivity":
		return "📝"
	default:
		return "📦"
	}
}
