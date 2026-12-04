package socialinteractions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/str"
)

// InteractionData is a model's interaction totals, and optionally one
// interactor's interaction states, keyed by the names in [KeyMaps].
type InteractionData map[string]any

// totals sums and counts the interactions in the database.
func totals(ctx context.Context, interactions *model.Builder[SocialInteraction]) (InteractionData, error) {
	keys := configOf(ctx).KeyMaps

	votes, err := interactions.Sum[int64](ctx, "votes")
	if err != nil {
		return nil, err
	}

	likes, err := interactions.WhereEq("liked", true).Count(ctx)
	if err != nil {
		return nil, err
	}

	dislikes, err := interactions.WhereEq("disliked", true).Count(ctx)
	if err != nil {
		return nil, err
	}

	reactions, err := interactions.WhereGt("reaction", 0).Count(ctx)
	if err != nil {
		return nil, err
	}

	return InteractionData{
		str.Plural(keys.Vote):     votes,
		str.Plural(keys.Like):     likes,
		str.Plural(keys.Dislike):  dislikes,
		str.Plural(keys.Reaction): reactions,
	}, nil
}

// withStates adds the interactor's own states, as the PHP interactionData
// attribute does.
func (d InteractionData) withStates(ctx context.Context, interaction SocialInteraction, item *SocialInteractionSave) InteractionData {
	cfg := configOf(ctx)
	keys := cfg.KeyMaps

	reaction, reacted := interaction.Reaction(ctx)
	shown := "like"
	if reacted {
		shown = reaction
	}

	icon := func(name string, active bool) string {
		if active {
			return cfg.IconClasses[name].Active
		}

		return cfg.IconClasses[name].Inactive
	}

	var listName *string
	if item != nil {
		listName = item.ListName
	}

	var reactionValue any
	if reacted {
		reactionValue = reaction
	}

	saved, voted, disliked := PastTense(keys.Save), PastTense(keys.Vote), PastTense(keys.Dislike)

	d[saved] = interaction.Saved
	d["list_name"] = listName
	d[voted] = interaction.Votes > 0
	d[PastTense(keys.Like)] = interaction.Liked
	d[PastTense(keys.React)] = interaction.Liked || reacted
	d["own"+str.Plural(keys.Vote)] = interaction.Votes
	d[disliked] = interaction.Disliked
	d[keys.Reaction] = reactionValue
	d[keys.Reaction+"_color"] = cfg.ReactionColors[shown]
	d["state_icons"] = map[string]string{
		saved:         icon("save", interaction.Saved),
		voted:         icon("vote", interaction.Votes > 0),
		disliked:      icon("dislike", interaction.Disliked),
		keys.Reaction: cfg.IconClasses[shown].Inactive,
	}

	return d
}
