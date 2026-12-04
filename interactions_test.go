package socialinteractions_test

import (
	"testing"

	"go.laravel.com/eventtest"

	si "github.com/toneflix/laravel-social-interactions-go"
)

func TestItLikesAnItem(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()
	by := si.By(newUser(t, ctx))

	for _, reaction := range []any{1, true, "like"} {
		if !c.Get(by.LeaveReaction(ctx, newPost(t, ctx), reaction)).Liked {
			t.Fatalf("expected %v to like the post", reaction)
		}
	}
}

func TestItUnlikesAnItem(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)
	by := si.By(user)

	for _, reaction := range []any{false, 0} {
		if c.Get(by.LeaveReaction(ctx, newPost(t, ctx), reaction)).Liked {
			t.Fatalf("expected %v not to like the post", reaction)
		}
	}

	if !c.Get(by.LeaveReaction(ctx, post, true)).Liked || !c.Get(si.On(post).IsLiked(ctx, user)) {
		t.Fatal("expected the post to be liked")
	}

	if c.Get(by.LeaveReaction(ctx, post, true)).Liked || c.Get(si.On(post).IsLiked(ctx, user)) {
		t.Fatal("expected liking again to unlike the post")
	}
}

func TestItDislikesAndUndislikesAnItem(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, func(cfg *si.Config) { cfg.EnableDislikes = true }).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	first := c.Get(si.By(user).LeaveReaction(ctx, post, "dislike"))
	if !first.Disliked || !c.Get(si.On(post).IsDisliked(ctx, user)) {
		t.Fatal("expected the post to be disliked")
	}

	second := c.Get(si.By(user).LeaveReaction(ctx, post, "dislike"))
	if second.Disliked || second.ID != first.ID {
		t.Fatalf("expected the same interaction undisliked, got %+v", second)
	}
}

func TestItVotesOnceByDefault(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	c.Get(si.On(post).GiveVote(ctx, user, true))

	if votes := c.Get(si.On(post).GiveVote(ctx, user, true)).Votes; votes != 1 {
		t.Fatalf("expected 1 vote, got %d", votes)
	}

	if !c.Get(si.On(post).IsVoted(ctx, user)) {
		t.Fatal("expected the post to be voted")
	}
}

func TestItUnvotesAnItem(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, func(cfg *si.Config) { cfg.EnableUnvote = true }).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	if votes := c.Get(si.On(post).GiveVote(ctx, user, true)).Votes; votes != 1 {
		t.Fatalf("expected 1 vote, got %d", votes)
	}

	if votes := c.Get(si.On(post).GiveVote(ctx, user, false)).Votes; votes != 0 {
		t.Fatalf("expected 0 votes, got %d", votes)
	}

	if c.Get(si.On(post).IsVoted(ctx, user)) {
		t.Fatal("expected the post not to be voted")
	}
}

func TestItVotesAnItemSeveralTimes(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, func(cfg *si.Config) { cfg.MultipleVotes = true }).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	for range 3 {
		c.Get(si.On(post).GiveVote(ctx, user, true))
	}

	if votes := c.Get(si.On(post).GiveVote(ctx, user, true)).Votes; votes != 4 {
		t.Fatalf("expected 4 votes, got %d", votes)
	}
}

func TestItUsesOneInteractionPerInteractorAndModel(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	liked := c.Get(si.By(user).LeaveReaction(ctx, post, 1))
	saved := c.Get(si.On(post).ToggleSave(ctx, user, true))

	if liked.ID != saved.ID {
		t.Fatalf("expected one interaction, got %d and %d", liked.ID, saved.ID)
	}

	if count := c.Get(si.On(post).SocialInteractions().Count(ctx)); count != 1 {
		t.Fatalf("expected 1 interaction on the post, got %d", count)
	}

	if count := c.Get(si.By(user).SocialInteracts().Count(ctx)); count != 1 {
		t.Fatalf("expected 1 interaction by the user, got %d", count)
	}
}

func TestItDispatchesTheInteractionEvent(t *testing.T) {
	c := tester{t}
	client := newApp(t)
	ctx := client.Context()
	user, post := newUser(t, ctx), newPost(t, ctx)
	dispatched := eventtest.New(client, eventtest.Only(si.SocialInteractionDone{}))

	c.Get(si.By(user).LeaveReaction(ctx, post, true))

	dispatched.AssertDispatched(func(e si.SocialInteractionDone) bool {
		return e.Action == "liked" && e.Interaction != nil && e.Interaction.Liked
	})
}

func TestItReportsReactionsAndLikesAsReacted(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)
	on := si.On(post)

	if c.Get(on.IsReacted(ctx, user)) {
		t.Fatal("expected no reaction")
	}

	c.Get(on.GiveVote(ctx, user, true))
	if c.Get(on.IsReacted(ctx, user)) {
		t.Fatal("expected a vote not to count as a reaction")
	}

	c.Get(si.By(user).LeaveReaction(ctx, post, true))
	if !c.Get(on.IsReacted(ctx, user)) {
		t.Fatal("expected a like to count as a reaction")
	}
}
