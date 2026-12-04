// Package migrations holds the tables of the social interactions package.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// All are the package's migrations.
var All = []db.Migration{
	{Name: "2024_06_30_213055_create_social_interactions_table", Run: createSocialInteractionsTable},
	{Name: "2024_06_30_213056_create_social_interaction_saves_table", Run: createSocialInteractionSavesTable},
}

func createSocialInteractionsTable(ctx context.Context) error {
	return schema.Create(ctx, "social_interactions", func(table *schema.Blueprint) {
		table.ID()
		table.NullableMorphs("interactor")
		table.NullableMorphs("interactable")
		table.Boolean("saved").Default(false)
		table.Integer("votes").Default(0)
		table.Boolean("liked").Default(false)
		table.Boolean("disliked").Default(false)
		table.TinyInteger("reaction").Nullable().Default(0)
		table.Timestamps()
	})
}

func createSocialInteractionSavesTable(ctx context.Context) error {
	return schema.Create(ctx, "social_interaction_saves", func(table *schema.Blueprint) {
		table.ID()
		table.NullableMorphs("interactor")
		table.ForeignID("interaction_id").Nullable().References("social_interactions").CascadeOnUpdate().NullOnDelete()
		table.NullableMorphs("saveable")
		table.Boolean("public").Default(false)
		table.String("list_name").Nullable()
		table.Timestamps()
	})
}
