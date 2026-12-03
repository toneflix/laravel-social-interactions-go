package socialinteractions

// SocialInteractionDone is dispatched after each interaction, with the action
// it performed: liked, disliked, reaction, saved, save_list or votes. Either
// Interaction or Save holds the written record.
type SocialInteractionDone struct {
	Interaction *SocialInteraction
	Save        *SocialInteractionSave
	Action      string
}
