package socialinteractions_test

import (
	"context"
	"errors"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	socialinteractions "github.com/toneflix/laravel-social-interactions-go"
)

type User struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type Post struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

var testMigrations = []db.Migration{
	{Name: "2024_01_01_000000_create_users_and_posts_tables", Run: func(ctx context.Context) error {
		err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.Timestamps()
		})
		if err != nil {
			return err
		}

		return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
			table.ID()
			table.String("title")
			table.Timestamps()
		})
	}},
}

// newApp returns a test application with the package installed and its
// settings changed by configure.
func newApp(t testing.TB, configure ...func(cfg *socialinteractions.Config)) *laraveltest.Client {
	t.Helper()

	client := laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Packages:   []laravel.Package{socialinteractions.New(configure...)},
		Migrations: testMigrations,
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)

	return client
}

func newUser(t testing.TB, ctx context.Context) *User {
	t.Helper()

	user := User{Name: "Obi"}
	must(t, model.Create(ctx, &user))

	return &user
}

func newPost(t testing.TB, ctx context.Context) *Post {
	t.Helper()

	post := Post{Title: "Hello"}
	must(t, model.Create(ctx, &post))

	return &post
}

func must(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

// tester fails its test on an error.
type tester struct {
	t testing.TB
}

// Get returns value, failing the test when err is not nil.
func (c tester) Get[T any](value T, err error) T {
	c.t.Helper()
	must(c.t, err)

	return value
}

func expectError(t testing.TB, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}
}
