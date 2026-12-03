// Package socialinteractions adds saves, votes, likes, dislikes and reactions
// between Laravel Go models.
//
// It is the Go port of the toneflix/social-interactions PHP package. Install
// it with [New] in laravel.Options.Packages, then interact through [By] and
// [On]:
//
//	interaction, err := socialinteractions.By(&user).LeaveReaction(r, &post, true)
//	voted, err := socialinteractions.On(&post).IsVoted(r, &user)
package socialinteractions

import (
	"context"

	laravel "go.laravel.com"

	"github.com/toneflix/laravel-social-interactions-go/migrations"
)

// SocialInteractions is the package and its service. Install it with
// laravel.Options.Packages.
type SocialInteractions struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function changes the default
// settings.
func New(configure ...func(cfg *Config)) *SocialInteractions {
	return &SocialInteractions{configure: configure}
}

// Register installs the package in an application.
func (s *SocialInteractions) Register(app *laravel.Registrar) error {
	s.cfg = DefaultConfig()

	for _, change := range s.configure {
		change(&s.cfg)
	}

	app.Services(s)
	app.Migrations(migrations.All...)

	return nil
}

// Config returns the package's settings.
func (s *SocialInteractions) Config() Config {
	return s.cfg
}

// From returns the package that ctx's application installed. It panics when
// the application didn't install the package.
func From(ctx context.Context) *SocialInteractions {
	return laravel.ServicesOf[*SocialInteractions](ctx)
}

func configOf(ctx context.Context) Config {
	return From(ctx).cfg
}
