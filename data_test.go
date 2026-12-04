package socialinteractions_test

import (
	"testing"

	si "github.com/toneflix/laravel-social-interactions-go"
)

func TestItBuildsTheInteractionData(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, func(cfg *si.Config) {
		cfg.EnableDislikes = true
		cfg.EnableReactions = true
		cfg.MultipleVotes = true
	}).Context()
	post := newPost(t, ctx)
	on := si.On(post)

	first := newUser(t, ctx)
	c.Get(si.By(first).LeaveReaction(ctx, post, "like"))
	c.Get(on.ToggleSave(ctx, first, true))
	c.Get(on.GiveVote(ctx, first, true))

	second := newUser(t, ctx)
	c.Get(si.By(second).LeaveReaction(ctx, post, "love"))
	c.Get(on.GiveVote(ctx, second, true))
	c.Get(on.GiveVote(ctx, second, true))

	third := newUser(t, ctx)
	c.Get(si.By(third).LeaveReaction(ctx, post, "dislike"))
	for range 3 {
		c.Get(on.GiveVote(ctx, third, true))
	}

	totals := c.Get(on.SocialInteractionData(ctx))
	if totals["votes"] != int64(6) || totals["likes"] != 1 || totals["dislikes"] != 1 || totals["reactions"] != 2 {
		t.Fatalf("unexpected totals %v", totals)
	}

	if _, ok := totals["voted"]; ok {
		t.Fatal("expected no interactor states without an interactor")
	}

	data := c.Get(on.SocialInteractionDataFor(ctx, third))
	icons := data["state_icons"].(map[string]string)
	if data["voted"] != true || data["ownvotes"] != int64(3) || data["disliked"] != true || data["reacted"] != false || icons["disliked"] != "fas fa-thumbs-down" {
		t.Fatalf("unexpected data for the third user %v", data)
	}

	data = c.Get(on.SocialInteractionDataFor(ctx, second))
	icons = data["state_icons"].(map[string]string)
	if data["reaction"] != "love" || data["reaction_color"] != "red" || data["reacted"] != true || icons["reaction"] != "fas fa-heart" {
		t.Fatalf("unexpected data for the second user %v", data)
	}

	data = c.Get(on.SocialInteractionDataFor(ctx, first))
	icons = data["state_icons"].(map[string]string)
	if data["saved"] != true || data["liked"] != true || icons["saved"] != "fas fa-bookmark" {
		t.Fatalf("unexpected data for the first user %v", data)
	}
}

func TestItUsesTheKeyMaps(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, func(cfg *si.Config) { cfg.KeyMaps.Vote = "star" }).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	c.Get(si.On(post).GiveVote(ctx, user, true))
	data := c.Get(si.On(post).SocialInteractionDataFor(ctx, user))

	if data["stars"] != int64(1) || data["starred"] != true || data["ownstars"] != int64(1) {
		t.Fatalf("unexpected data %v", data)
	}
}

func TestAnInteractorWithoutInteractionsHasEmptyStates(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()

	data := c.Get(si.On(newPost(t, ctx)).SocialInteractionDataFor(ctx, newUser(t, ctx)))

	if data["saved"] != false || data["reaction"] != nil || data["reaction_color"] != "blue" {
		t.Fatalf("unexpected data %v", data)
	}
}

func TestItFormsThePastTense(t *testing.T) {
	for word, want := range map[string]string{"save": "saved", "react": "reacted", "give": "gave", "star": "starred"} {
		if got := si.PastTense(word); got != want {
			t.Fatalf("expected %q for %q, got %q", want, word, got)
		}
	}
}
