package socialinteractions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// SocialInteraction is one interactor's interactions with one model: its save,
// votes, like, dislike and reaction.
type SocialInteraction struct {
	ID               int64   `json:"id"`
	InteractorType   *string `json:"interactor_type"`
	InteractorID     *int64  `json:"interactor_id"`
	InteractableType *string `json:"interactable_type"`
	InteractableID   *int64  `json:"interactable_id"`
	Saved            bool    `json:"saved" db:",default"`
	Votes            int64   `json:"votes" db:",default"`
	Liked            bool    `json:"liked" db:",default"`
	Disliked         bool    `json:"disliked" db:",default"`
	// ReactionPosition is the stored reaction. Read it by name with
	// [SocialInteraction.Reaction].
	ReactionPosition *int64     `json:"reaction_position" db:"reaction,default"`
	CreatedAt        *time.Time `json:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at"`

	SavedItem *SocialInteractionSave `json:"saved_item,omitzero" model:"has_one,foreign_key=interaction_id"`
}

// SocialInteractionSave is a model saved to one of an interactor's lists.
type SocialInteractionSave struct {
	ID             int64      `json:"id"`
	InteractorType *string    `json:"interactor_type"`
	InteractorID   *int64     `json:"interactor_id"`
	InteractionID  *int64     `json:"interaction_id"`
	SaveableType   *string    `json:"saveable_type"`
	SaveableID     *int64     `json:"saveable_id"`
	Public         bool       `json:"public" db:",default"`
	ListName       *string    `json:"list_name"`
	CreatedAt      *time.Time `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`
}

// Reaction returns the reaction's name: the stored reaction when reactions are
// enabled, otherwise like when the model is liked.
func (i SocialInteraction) Reaction(ctx context.Context) (string, bool) {
	cfg := configOf(ctx)

	if !cfg.EnableReactions {
		return "like", i.Liked
	}

	if i.ReactionPosition == nil {
		return "", false
	}

	return cfg.ReactionName(*i.ReactionPosition)
}

// Deleting unsaves the interaction that the save belonged to.
func (s *SocialInteractionSave) Deleting(ctx context.Context) error {
	if s.InteractionID == nil {
		return nil
	}

	_, err := model.Query[SocialInteraction]().WhereEq("id", *s.InteractionID).Update(ctx, db.Values{"saved": false})

	return err
}

// ListScope narrows saves to the named list.
func ListScope(name string) func(*model.Builder[SocialInteractionSave]) *model.Builder[SocialInteractionSave] {
	return func(q *model.Builder[SocialInteractionSave]) *model.Builder[SocialInteractionSave] {
		return q.WhereEq("list_name", name)
	}
}
