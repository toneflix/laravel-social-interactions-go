package socialinteractions

import "slices"

// Config is the package's settings, the counterpart of the PHP package's
// social-interactions.php file.
type Config struct {
	// MultipleVotes lets an interactor vote for the same model more than once.
	MultipleVotes bool
	// EnableUnvote lets GiveVote(.., false) reset an interactor's votes.
	EnableUnvote bool
	// EnableDislikes allows the dislike reaction.
	EnableDislikes bool
	// EnableReactions stores named reactions instead of plain likes.
	EnableReactions bool
	// EnableSaveLists allows saving models to named lists.
	EnableSaveLists bool
	// AvailableReactions are the reactions an interactor may leave, stored by
	// their position starting from 1.
	AvailableReactions []string
	// KeyMaps are the names used for the keys of the interaction data.
	KeyMaps KeyMaps
	// IconClasses are the icons for each reaction and interaction state.
	IconClasses map[string]Icon
	// ReactionColors are the colors for each reaction.
	ReactionColors map[string]string
}

// KeyMaps are the names used for the keys of the interaction data.
type KeyMaps struct {
	Vote, Like, Save, React, Dislike, Reaction string
}

// Icon is an icon class, or an inactive and active pair of classes.
type Icon struct {
	Inactive, Active string
}

// Single returns an icon that has one class.
func Single(class string) Icon {
	return Icon{Inactive: class, Active: class}
}

// DefaultConfig returns the settings of the PHP package's config file.
func DefaultConfig() Config {
	return Config{
		AvailableReactions: []string{"like", "love", "haha", "wow", "sad", "angry"},
		KeyMaps: KeyMaps{
			Vote: "vote", Like: "like", Save: "save", React: "react", Dislike: "dislike", Reaction: "reaction",
		},
		IconClasses: map[string]Icon{
			"love":    Single("fas fa-heart"),
			"haha":    Single("fas fa-face-laugh"),
			"wow":     Single("fas fa-face-surprise"),
			"sad":     Single("fas fa-face-sad-tear"),
			"angry":   Single("fas fa-face-angry"),
			"like":    {Inactive: "far fa-thumbs-up", Active: "fas fa-thumbs-up"},
			"save":    {Inactive: "far fa-bookmark", Active: "fas fa-bookmark"},
			"vote":    {Inactive: "far fa-check-circle", Active: "fas fa-check-circle"},
			"dislike": {Inactive: "far fa-thumbs-down", Active: "fas fa-thumbs-down"},
		},
		ReactionColors: map[string]string{
			"like": "blue", "love": "red", "haha": "yellow", "wow": "yellow", "sad": "yellow", "angry": "orange",
		},
	}
}

// ReactionName returns the name of a stored reaction position, which starts
// from 1.
func (c Config) ReactionName(position int64) (string, bool) {
	if position < 1 || position > int64(len(c.AvailableReactions)) {
		return "", false
	}

	return c.AvailableReactions[position-1], true
}

// ReactionPosition returns the stored position of a named reaction, which
// starts from 1.
func (c Config) ReactionPosition(name string) (int64, bool) {
	index := slices.Index(c.AvailableReactions, name)

	return int64(index + 1), index >= 0
}
