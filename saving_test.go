package socialinteractions_test

import (
	"slices"
	"testing"

	"go.laravel.com/model"

	si "github.com/toneflix/laravel-social-interactions-go"
)

func saveLists(cfg *si.Config) {
	cfg.EnableSaveLists = true
}

func TestItSavesAnItem(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	if !c.Get(si.On(post).ToggleSave(ctx, user, true)).Saved || !c.Get(si.On(post).IsSaved(ctx, user)) {
		t.Fatal("expected the post to be saved")
	}
}

func TestItUnsavesASavedItem(t *testing.T) {
	c := tester{t}
	ctx := newApp(t).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	c.Get(si.On(post).ToggleSave(ctx, user, true))

	if c.Get(si.On(post).ToggleSave(ctx, user, false)).Saved || c.Get(si.On(post).IsSaved(ctx, user)) {
		t.Fatal("expected the post to be unsaved")
	}
}

func TestItSavesAnItemToAList(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, saveLists).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	interaction := c.Get(si.On(post).ToggleSaveToList(ctx, user, true, "default", true))
	item := c.Get(model.Query[si.SocialInteractionSave]().WhereEq("interaction_id", interaction.ID).First(ctx))

	if *item.SaveableID != post.ID || *item.ListName != "default" || !item.Public {
		t.Fatalf("unexpected save %+v", item)
	}

	if !c.Get(si.On(post).IsSaved(ctx, user, "default")) {
		t.Fatal("expected the post to be saved to the list")
	}
}

func TestItUnsavesAnItemFromAList(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, saveLists).Context()
	user, post := newUser(t, ctx), newPost(t, ctx)

	c.Get(si.On(post).ToggleSaveToList(ctx, user, true, "default", false))
	interaction := c.Get(si.On(post).ToggleSaveToList(ctx, user, false, "default", false))

	if interaction.Saved || c.Get(si.On(post).IsSaved(ctx, user, "default")) {
		t.Fatal("expected the post to be removed from the list")
	}

	if c.Get(si.On(post).SocialInteractionSaves().Exists(ctx)) {
		t.Fatal("expected the save to be deleted")
	}
}

func TestItCountsTheItemsInAList(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, saveLists).Context()
	user := newUser(t, ctx)

	for range 4 {
		c.Get(si.On(newPost(t, ctx)).ToggleSaveToList(ctx, user, true, "default", false))
	}

	if count := c.Get(si.By(user).SavedSocialInteracts().Scope(si.ListScope("default")).Count(ctx)); count != 4 {
		t.Fatalf("expected 4 saves, got %d", count)
	}
}

func TestItListsAndDeletesTheSavedLists(t *testing.T) {
	c := tester{t}
	ctx := newApp(t, saveLists).Context()
	user := newUser(t, ctx)
	by := si.By(user)

	for _, list := range []string{"default", "default", "reusable", "reusable", "reusable", "dance"} {
		c.Get(si.On(newPost(t, ctx)).ToggleSaveToList(ctx, user, true, list, false))
	}

	expectLists := func(limit int, want ...string) {
		t.Helper()

		if got := c.Get(by.SavedSocialLists(ctx, limit)); !slices.Equal(got, want) {
			t.Fatalf("expected lists %v, got %v", want, got)
		}
	}

	expectLists(10, "dance", "default", "reusable")
	expectLists(1, "dance")

	if deleted := c.Get(by.DeleteSavedSocialList(ctx, "reusable")); deleted != 3 {
		t.Fatalf("expected 3 deleted saves, got %d", deleted)
	}

	expectLists(10, "dance", "default")

	if saved := c.Get(by.SocialInteracts().WhereEq("saved", true).Count(ctx)); saved != 3 {
		t.Fatalf("expected 3 saved interactions, got %d", saved)
	}

	if deleted := c.Get(by.DeleteAllSavedSocialLists(ctx)); deleted != 3 {
		t.Fatalf("expected 3 deleted saves, got %d", deleted)
	}

	expectLists(10)
}
