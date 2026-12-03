package socialinteractions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Interactor is a model that interacts with other models, such as a user. The
// counterpart of the PHP CanSocialInteract trait.
type Interactor struct {
	ref ref
}

// By returns the interactions of a model, whose key must be an integer.
func By[I any](i *I) Interactor {
	return Interactor{ref: refOf(i)}
}

// SocialInteracts returns a query of the interactions the model left on other
// models.
func (b Interactor) SocialInteracts() *model.Builder[SocialInteraction] {
	return model.Query[SocialInteraction]().Scope(interactorScope(b.ref))
}

// SavedSocialInteracts returns a query of the models this model saved to
// lists.
func (b Interactor) SavedSocialInteracts() *model.Builder[SocialInteractionSave] {
	return model.Query[SocialInteractionSave]().
		WhereEq("interactor_type", b.ref.Type).
		WhereEq("interactor_id", b.ref.ID)
}

// SavedSocialLists returns up to limit names of the lists the model saved to,
// in alphabetical order.
func (b Interactor) SavedSocialLists(ctx context.Context, limit int) ([]string, error) {
	return b.SavedSocialInteracts().
		WhereNotNull("list_name").
		Distinct().
		OrderBy("list_name").
		Limit(limit).
		Pluck[string](ctx, "list_name")
}

// DeleteSavedSocialList deletes one saved list and unsaves the interactions it
// held. It returns the number of saves deleted.
func (b Interactor) DeleteSavedSocialList(ctx context.Context, name string) (int64, error) {
	return b.deleteSaves(ctx, b.SavedSocialInteracts().Scope(ListScope(name)))
}

// DeleteAllSavedSocialLists deletes every saved list and unsaves the
// interactions they held. It returns the number of saves deleted.
func (b Interactor) DeleteAllSavedSocialLists(ctx context.Context) (int64, error) {
	return b.deleteSaves(ctx, b.SavedSocialInteracts())
}

// LeaveReaction leaves a reaction on a model, as [Interactable.React] does.
func (b Interactor) LeaveReaction[M any](ctx context.Context, interactable *M, reaction any) (SocialInteraction, error) {
	return On(interactable).react(ctx, b.ref, reaction)
}

func (b Interactor) deleteSaves(ctx context.Context, saves *model.Builder[SocialInteractionSave]) (int64, error) {
	_, err := model.Query[SocialInteraction]().
		WhereIn("id", saves.Select("interaction_id")).
		Update(ctx, db.Values{"saved": false})
	if err != nil {
		return 0, err
	}

	return saves.Delete(ctx)
}
