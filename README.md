# Laravel Social Interactions for Go

Saves, votes, likes, dislikes and reactions between [Laravel Go](https://go.laravel.com) models. It's the Go port of [toneflix/laravel-social-interactions](https://github.com/toneflix/laravel-social-interactions), with the same tables, options, events and error messages.

## Requirements

- Go 1.27 or newer
- `go.laravel.com` v0.2, with a database driver
- Models whose key is an integer

## Installation

```shell
go get github.com/toneflix/laravel-social-interactions-go
```

Install the package in `bootstrap/app.go`. It adds the `social_interactions` and `social_interaction_saves` migrations, so run `migrate` afterwards:

```go
import socialinteractions "github.com/toneflix/laravel-social-interactions-go"

return laravel.Options{
	// ...
	Packages: []laravel.Package{
		socialinteractions.New(),
	},
}
```

## Configuration

`Config` holds the same options as the PHP `social-interactions.php` file, with the same defaults. Change them with the functions you pass to `New`:

```go
socialinteractions.New(func(cfg *socialinteractions.Config) {
	cfg.EnableReactions = true
	cfg.EnableDislikes = true
	cfg.EnableSaveLists = true
	cfg.KeyMaps.Vote = "star"
})
```

| Option | Default |
| --- | --- |
| `MultipleVotes`, `EnableUnvote`, `EnableDislikes`, `EnableReactions`, `EnableSaveLists` | `false` |
| `AvailableReactions` | `like`, `love`, `haha`, `wow`, `sad`, `angry` |
| `KeyMaps` | `vote`, `like`, `save`, `react`, `dislike`, `reaction` |
| `IconClasses` | Font Awesome classes, as an `Icon` with inactive and active classes, or `Single(class)` |
| `ReactionColors` | `like` is blue, `love` red, `angry` orange, the rest yellow |

## Usage

`socialinteractions.By(&user)` gives the methods of the PHP `CanSocialInteract` trait, and `socialinteractions.On(&post)` gives those of `HasSocialInteractions`. Every model with an integer key works with both.

```go
import si "github.com/toneflix/laravel-social-interactions-go"

// Likes, dislikes and reactions. Leaving the same like or dislike again removes it.
interaction, err := si.By(&user).LeaveReaction(r, &post, true)
interaction, err = si.By(&user).LeaveReaction(r, &post, "dislike")
interaction, err = si.On(&post).React(r, &user, "love")
interaction, err = si.On(&post).React(r, &user, 2)

liked, err := si.On(&post).IsLiked(r, &user)
disliked, err := si.On(&post).IsDisliked(r, &user)
reacted, err := si.On(&post).IsReacted(r, &user)
name, ok := interaction.Reaction(r)

// Votes
interaction, err = si.On(&post).GiveVote(r, &user, true)
voted, err := si.On(&post).IsVoted(r, &user)

// Saves and lists
interaction, err = si.On(&post).ToggleSave(r, &user, true)
interaction, err = si.On(&post).ToggleSaveToList(r, &user, true, "default", false)
saved, err := si.On(&post).IsSaved(r, &user, "default")

lists, err := si.By(&user).SavedSocialLists(r, 50)
deleted, err := si.By(&user).DeleteSavedSocialList(r, "default")
deleted, err = si.By(&user).DeleteAllSavedSocialLists(r)

// Relationships, as model queries you can filter and paginate
interactions, err := si.On(&post).SocialInteractions().Paginate(r, r.Page(10))
saves, err := si.By(&user).SavedSocialInteracts().Scope(si.ListScope("default")).Get(r)
interaction, found, err := si.On(&post).ModelInteraction(r, &user)

// Interaction data
totals, err := si.On(&post).SocialInteractionData(r)
data, err := si.On(&post).SocialInteractionDataFor(r, &user)
```

Every interaction dispatches `SocialInteractionDone`, with the written record in `Interaction` or `Save` and the action (`liked`, `disliked`, `reaction`, `saved`, `save_list` or `votes`) in `Action`.

| PHP | Go |
| --- | --- |
| `$user->...` (`CanSocialInteract`) | `si.By(&user)....` |
| `$post->...` (`HasSocialInteractions`) | `si.On(&post)....` |
| `leaveReaction`, `react`, `giveVote`, `toggleSave`, `toggleSaveToList` | `LeaveReaction`, `React`, `GiveVote`, `ToggleSave`, `ToggleSaveToList` |
| `isSaved`, `isVoted`, `isLiked`, `isDisliked`, `isReacted` | `IsSaved`, `IsVoted`, `IsLiked`, `IsDisliked`, `IsReacted` |
| `socialInteractions`, `socialInteractionSaves`, `socialInteracts`, `savedSocialInteracts` | the same names, returning model queries |
| `$interaction->reaction` | `interaction.Reaction(ctx)` |
| `$interaction->savedItem` | the `saved_item` relationship, such as `With("saved_item")` |
| `socialInteractionData($user)` | `SocialInteractionDataFor(ctx, &user)` |
| `deleteSavedSocialList(true)` | `DeleteAllSavedSocialLists(ctx)` |
| `InvalidInteractionException` | `*si.Error`, matched with `errors.Is` against `ErrDislikeDisabled`, `ErrSaveListDisabled`, `ErrReactionsDisabled` or `ErrInvalidReaction` |

### Differences from the PHP package

- The table names are fixed as `social_interactions` and `social_interaction_saves`. The `tables` option doesn't exist.
- Go has no traits, so `By` and `On` take the place of `CanSocialInteract` and `HasSocialInteractions`, and any model with an integer key can take part. There's no `SocialInteractions` facade, and no `InvalidInteractionException::message` error for a model without the trait.
- The morph type column stores the model's morph name, such as `post`, rather than the PHP class name.
- `saved`, `votes`, `liked` and `disliked` aren't nullable.
- `SavedSocialLists` takes a limit, returns the names in alphabetical order and leaves out saves without a list name. `DeleteSavedSocialList` returns how many saves it deleted, rather than the remaining lists, and unsaves every interaction the deleted lists held. The PHP package unsaved only the first.
- `IsReacted` and the `reactions` total count a like or a stored reaction. The PHP package also counted interactions whose reaction column held `0`, such as a vote.
- The `state_icons` show the active class when the state is on, for the saved, voted and disliked states, as the PHP README documents. The PHP package picked the icon from the saved state for all three.
- `ModelInteraction` reports whether the interaction exists, rather than returning an unsaved model.
- Interaction errors respond with a `422` status.

## Testing

```shell
go test ./...
```

The tests run against an in-memory SQLite database.

## License

MIT. See [LICENSE.md](LICENSE.md).
