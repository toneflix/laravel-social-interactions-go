package socialinteractions_test

import (
	"testing"

	si "github.com/toneflix/laravel-social-interactions-go"
)

func TestSavingToAListFailsWhenSaveListsAreDisabled(t *testing.T) {
	ctx := newApp(t).Context()

	_, err := si.On(newPost(t, ctx)).ToggleSaveToList(ctx, newUser(t, ctx), true, "default", false)

	expectError(t, err, si.ErrSaveListDisabled)
	if err.Error() != "Saving to lists is disabled." {
		t.Fatalf("unexpected message %q", err)
	}
}

func TestDislikingFailsWhenDislikesAreDisabled(t *testing.T) {
	ctx := newApp(t).Context()

	_, err := si.By(newUser(t, ctx)).LeaveReaction(ctx, newPost(t, ctx), "dislike")

	expectError(t, err, si.ErrDislikeDisabled)
	if err.Error() != "Dislike are disabled." {
		t.Fatalf("unexpected message %q", err)
	}
}

func TestReactingFailsWhenReactionsAreDisabled(t *testing.T) {
	ctx := newApp(t).Context()

	_, err := si.By(newUser(t, ctx)).LeaveReaction(ctx, newPost(t, ctx), "love")

	expectError(t, err, si.ErrReactionsDisabled)
	if err.Error() != "Reactions are disabled." {
		t.Fatalf("unexpected message %q", err)
	}
}

func TestAnUnknownReactionIsInvalid(t *testing.T) {
	ctx := newApp(t).Context()

	for _, reaction := range []any{"meh", 3.5, nil} {
		_, err := si.By(newUser(t, ctx)).LeaveReaction(ctx, newPost(t, ctx), reaction)

		expectError(t, err, si.ErrInvalidReaction)
		if err.Error() != `Invalid Reaction: Send "true" to like or "false" to unlike.` {
			t.Fatalf("unexpected message %q", err)
		}
	}
}

func TestAnUnknownReactionListsTheAvailableReactions(t *testing.T) {
	ctx := newApp(t, func(cfg *si.Config) { cfg.EnableReactions = true }).Context()

	_, err := si.By(newUser(t, ctx)).LeaveReaction(ctx, newPost(t, ctx), 9)

	want := "Invalid reaction, supported reactions include: 1: like, 2: love, 3: haha, 4: wow, 5: sad, 6: angry"
	if err == nil || err.Error() != want {
		t.Fatalf("expected %q, got %v", want, err)
	}
}
