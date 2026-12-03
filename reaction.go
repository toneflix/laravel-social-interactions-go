package socialinteractions

import (
	"fmt"
	"reflect"
)

// resolved is what a validated reaction writes, and the action its event
// reports.
type resolved struct {
	togglesLike bool
	isDislike   bool
	stored      *int64
	action      string
}

// resolveReaction validates a reaction (a bool, an integer position or a
// name) against the configuration, in the PHP package's order.
func resolveReaction(reaction any, cfg Config) (resolved, error) {
	like, isBool := reaction.(bool)
	name, isName := reaction.(string)
	position, isPosition := toInt64(reaction)
	reactions := int64(len(cfg.AvailableReactions))

	_, isAvailable := cfg.ReactionPosition(name)
	isDislike := isName && name == "dislike"

	known := isBool || (isPosition && position >= 0 && position <= reactions) || isDislike || (isName && isAvailable)
	if !known {
		return resolved{}, invalidReaction(cfg)
	}

	if isDislike && !cfg.EnableDislikes {
		return resolved{}, ErrDislikeDisabled
	}

	needsReactions := (isPosition && position >= 2) || (isName && name != "like" && name != "dislike")
	if needsReactions && !cfg.EnableReactions {
		return resolved{}, ErrReactionsDisabled
	}

	r := resolved{
		togglesLike: (isBool && like) || (isPosition && position == 1) || (isName && name == "like"),
		isDislike:   isDislike,
	}

	if cfg.EnableReactions {
		var stored int64

		switch {
		case isBool && like:
			stored = 1
		case isPosition:
			stored = position
		case isName:
			stored, _ = cfg.ReactionPosition(name)
		}

		r.stored = &stored
	}

	switch {
	case isBool:
		r.action = "liked"
	case cfg.EnableReactions:
		r.action = "reaction"
	case isPosition && position == 0:
		r.action = ""
	case isPosition && position == 1:
		r.action = "liked"
	case isPosition:
		r.action = fmt.Sprintf("%dd", position)
	default:
		r.action = name + "d"
	}

	return r, nil
}

// toInt64 reads any integer value.
func toInt64(value any) (int64, bool) {
	v := reflect.ValueOf(value)

	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return int64(v.Uint()), true
	}

	return 0, false
}
