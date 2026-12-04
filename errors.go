package socialinteractions

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// The errors for interactions the configuration doesn't allow, mirroring the
// PHP package's InvalidInteractionException.
var (
	ErrDislikeDisabled   = &Error{Message: "Dislike are disabled."}
	ErrSaveListDisabled  = &Error{Message: "Saving to lists is disabled."}
	ErrReactionsDisabled = &Error{Message: "Reactions are disabled."}
	// ErrInvalidReaction matches, with errors.Is, every invalid reaction error.
	ErrInvalidReaction = errors.New("socialinteractions: invalid reaction")
)

// Error is an interaction the configuration doesn't allow. It responds with a
// 422 status.
type Error struct {
	Message         string
	invalidReaction bool
}

func (e *Error) Error() string {
	return e.Message
}

// StatusCode returns the error's HTTP status.
func (e *Error) StatusCode() int {
	return http.StatusUnprocessableEntity
}

// Is reports whether the error is [ErrInvalidReaction].
func (e *Error) Is(target error) bool {
	return target == ErrInvalidReaction && e.invalidReaction
}

func invalidReaction(cfg Config) *Error {
	if !cfg.EnableReactions {
		return &Error{Message: `Invalid Reaction: Send "true" to like or "false" to unlike.`, invalidReaction: true}
	}

	reactions := make([]string, len(cfg.AvailableReactions))
	for i, reaction := range cfg.AvailableReactions {
		reactions[i] = fmt.Sprintf("%d: %s", i+1, reaction)
	}

	return &Error{
		Message:         "Invalid reaction, supported reactions include: " + strings.Join(reactions, ", "),
		invalidReaction: true,
	}
}
