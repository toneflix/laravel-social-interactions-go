package socialinteractions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
)

// Interactable is a model that interactors interact with, such as a post. The
// counterpart of the PHP HasSocialInteractions trait.
type Interactable struct {
	ref ref
}

// On returns the interactions of a model, whose key must be an integer.
func On[M any](m *M) Interactable {
	return Interactable{ref: refOf(m)}
}

// SocialInteractions returns a query of the interactions left on the model.
func (o Interactable) SocialInteractions() *model.Builder[SocialInteraction] {
	return model.Query[SocialInteraction]().
		WhereEq("interactable_type", o.ref.Type).
		WhereEq("interactable_id", o.ref.ID)
}

// SocialInteractionSaves returns a query of the model's saves in interactors'
// lists.
func (o Interactable) SocialInteractionSaves() *model.Builder[SocialInteractionSave] {
	return model.Query[SocialInteractionSave]().
		WhereEq("saveable_type", o.ref.Type).
		WhereEq("saveable_id", o.ref.ID)
}

// SocialInteractionData returns the totals of the model's votes, likes,
// dislikes and reactions.
func (o Interactable) SocialInteractionData(ctx context.Context) (InteractionData, error) {
	return totals(ctx, o.SocialInteractions())
}

// SocialInteractionDataFor returns the totals of the model's interactions,
// with the interactor's own interaction states.
func (o Interactable) SocialInteractionDataFor[I any](ctx context.Context, interactor *I) (InteractionData, error) {
	data, err := totals(ctx, o.SocialInteractions())
	if err != nil {
		return nil, err
	}

	interaction, found, err := o.ModelInteraction(ctx, interactor)
	if err != nil {
		return nil, err
	}

	var item *SocialInteractionSave
	if found {
		saved, err := model.Query[SocialInteractionSave]().WhereEq("interaction_id", interaction.ID).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		if err == nil {
			item = &saved
		}
	}

	return data.withStates(ctx, interaction, item), nil
}

// React leaves a reaction on the model: true or false to like or unlike, a
// reaction position starting from 1, or a reaction name such as love or
// dislike.
func (o Interactable) React[I any](ctx context.Context, interactor *I, reaction any) (SocialInteraction, error) {
	return o.react(ctx, refOf(interactor), reaction)
}

func (o Interactable) react(ctx context.Context, by ref, reaction any) (SocialInteraction, error) {
	resolved, err := resolveReaction(reaction, configOf(ctx))
	if err != nil {
		return SocialInteraction{}, err
	}

	interaction, _, err := model.FirstOrCreate[SocialInteraction](ctx, o.between(by), nil)
	if err != nil {
		return SocialInteraction{}, err
	}

	err = model.Update(ctx, &interaction, db.Values{
		"liked":    !resolved.isDislike && resolved.togglesLike && !interaction.Liked,
		"disliked": resolved.isDislike && !interaction.Disliked,
		"reaction": resolved.stored,
	})
	if err != nil {
		return SocialInteraction{}, err
	}

	return interaction, event.Dispatch(ctx, SocialInteractionDone{Interaction: &interaction, Action: resolved.action})
}

// ToggleSave saves or unsaves the model.
func (o Interactable) ToggleSave[I any](ctx context.Context, interactor *I, save bool) (SocialInteraction, error) {
	interaction, err := o.save(ctx, refOf(interactor), save)
	if err != nil {
		return SocialInteraction{}, err
	}

	return interaction, event.Dispatch(ctx, SocialInteractionDone{Interaction: &interaction, Action: "saved"})
}

// ToggleSaveToList saves the model to, or removes it from, one of the
// interactor's lists.
func (o Interactable) ToggleSaveToList[I any](ctx context.Context, interactor *I, save bool, listName string, public bool) (SocialInteraction, error) {
	if !configOf(ctx).EnableSaveLists {
		return SocialInteraction{}, ErrSaveListDisabled
	}

	by := refOf(interactor)

	interaction, err := o.save(ctx, by, save)
	if err != nil {
		return SocialInteraction{}, err
	}

	item, _, err := model.FirstOrCreate[SocialInteractionSave](ctx, db.Values{
		"interaction_id":  interaction.ID,
		"list_name":       listName,
		"saveable_type":   o.ref.Type,
		"saveable_id":     o.ref.ID,
		"interactor_type": by.Type,
		"interactor_id":   by.ID,
	}, nil)
	if err != nil {
		return SocialInteraction{}, err
	}

	if save {
		err = model.Update(ctx, &item, db.Values{"public": public})
	} else {
		err = model.Delete(ctx, &item)
	}
	if err != nil {
		return SocialInteraction{}, err
	}

	if err := event.Dispatch(ctx, SocialInteractionDone{Save: &item, Action: "save_list"}); err != nil {
		return SocialInteraction{}, err
	}

	return model.Fresh(ctx, &interaction)
}

// GiveVote votes for the model, or resets the interactor's votes when vote is
// false and unvoting is enabled.
func (o Interactable) GiveVote[I any](ctx context.Context, interactor *I, vote bool) (SocialInteraction, error) {
	cfg := configOf(ctx)

	interaction, _, err := model.FirstOrCreate[SocialInteraction](ctx, o.between(refOf(interactor)), nil)
	if err != nil {
		return SocialInteraction{}, err
	}

	switch {
	case vote && (interaction.Votes < 1 || cfg.MultipleVotes):
		err = model.Increment(ctx, &interaction, "votes", 1)
	case cfg.EnableUnvote:
		err = model.Update(ctx, &interaction, db.Values{"votes": 0})
	}
	if err != nil {
		return SocialInteraction{}, err
	}

	return interaction, event.Dispatch(ctx, SocialInteractionDone{Interaction: &interaction, Action: "votes"})
}

// ModelInteraction returns the interactor's interaction with the model, and
// whether it has one.
func (o Interactable) ModelInteraction[I any](ctx context.Context, interactor *I) (SocialInteraction, bool, error) {
	interaction, err := o.SocialInteractions().Scope(interactorScope(refOf(interactor))).First(ctx)
	if db.IsNotFound(err) {
		return SocialInteraction{}, false, nil
	}

	return interaction, err == nil, err
}

// IsSaved reports whether the interactor saved the model. With a list name, it
// also reports true when the model is in that list.
func (o Interactable) IsSaved[I any](ctx context.Context, interactor *I, list ...string) (bool, error) {
	return o.SocialInteractions().
		Scope(interactorScope(refOf(interactor))).
		WhereGroup(func(q *model.Builder[SocialInteraction]) *model.Builder[SocialInteraction] {
			q = q.WhereEq("saved", true)

			for _, name := range list {
				q = q.OrWhereHas("saved_item", ListScope(name))
			}

			return q
		}).
		Exists(ctx)
}

// IsVoted reports whether the interactor voted for the model.
func (o Interactable) IsVoted[I any](ctx context.Context, interactor *I) (bool, error) {
	return o.SocialInteractions().Scope(interactorScope(refOf(interactor))).WhereGt("votes", 0).Exists(ctx)
}

// IsReacted reports whether the interactor liked the model or left a reaction
// on it.
func (o Interactable) IsReacted[I any](ctx context.Context, interactor *I) (bool, error) {
	return o.SocialInteractions().
		Scope(interactorScope(refOf(interactor))).
		WhereGroup(func(q *model.Builder[SocialInteraction]) *model.Builder[SocialInteraction] {
			return q.WhereEq("liked", true).OrWhereGt("reaction", 0)
		}).
		Exists(ctx)
}

// IsLiked reports whether the interactor liked the model.
func (o Interactable) IsLiked[I any](ctx context.Context, interactor *I) (bool, error) {
	return o.SocialInteractions().Scope(interactorScope(refOf(interactor))).WhereEq("liked", true).Exists(ctx)
}

// IsDisliked reports whether the interactor disliked the model.
func (o Interactable) IsDisliked[I any](ctx context.Context, interactor *I) (bool, error) {
	return o.SocialInteractions().Scope(interactorScope(refOf(interactor))).WhereEq("disliked", true).Exists(ctx)
}

// between returns the columns that identify the interaction of an interactor
// with the model.
func (o Interactable) between(by ref) db.Values {
	return db.Values{
		"interactable_type": o.ref.Type,
		"interactable_id":   o.ref.ID,
		"interactor_type":   by.Type,
		"interactor_id":     by.ID,
	}
}

// save sets whether the interactor saved the model, creating the interaction
// when it has none.
func (o Interactable) save(ctx context.Context, by ref, saved bool) (SocialInteraction, error) {
	interaction, _, err := model.UpdateOrCreate[SocialInteraction](ctx, o.between(by), db.Values{"saved": saved})

	return interaction, err
}

func interactorScope(by ref) func(*model.Builder[SocialInteraction]) *model.Builder[SocialInteraction] {
	return func(q *model.Builder[SocialInteraction]) *model.Builder[SocialInteraction] {
		return q.WhereEq("interactor_type", by.Type).WhereEq("interactor_id", by.ID)
	}
}
