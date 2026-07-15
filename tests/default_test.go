package test

import (
	"testing"

	"github.com/migege/milog/models"
)

func TestPostLink(t *testing.T) {
	post := models.NewPost()
	post.PostSlug = "hello-world"

	if got, want := post.PostLink(), "/post/hello-world"; got != want {
		t.Fatalf("PostLink() = %q, want %q", got, want)
	}
}
