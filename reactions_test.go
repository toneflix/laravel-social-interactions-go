package socialinteractions_test

import (
	"testing"

	si "github.com/toneflix/laravel-social-interactions-go"
)

func reactions(cfg *si.Config) {
	cfg.EnableReactions = true
}

func TestItReactsByPositionAndByName(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, reactions).Context()
	by := si.By(newUser(t, ctx))

	for position, name := range []string{"like", "love", "haha", "wow", "sad", "angry"} {
		for _, reaction := range []any{position + 1, name} {
			interaction := c.Get(by.LeaveReaction(ctx, newPost(t, ctx), reaction))

			if got, _ := interaction.Reaction(ctx); got != name {
				t.Fatalf("expected %v to react %q, got %q", reaction, name, got)
			}
		}
	}
}

func TestReactingAgainReplacesTheReaction(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, reactions).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	c.Get(si.By(user).LeaveReaction(ctx, post, "love"))
	interaction := c.Get(si.By(user).LeaveReaction(ctx, post, "wow"))

	if got, _ := interaction.Reaction(ctx); got != "wow" || interaction.Liked {
		t.Fatalf("expected wow without a like, got %q and %v", got, interaction.Liked)
	}
}
