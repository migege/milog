package controllers

import (
	"errors"
	"net/url"
	"testing"

	"github.com/migege/milog/models"
)

func TestParsePostForm(t *testing.T) {
	t.Parallel()

	valid := url.Values{
		"post-title":      {"  A title  "},
		"post-slug":       {"  a-title  "},
		"post-content":    {"<p>Body</p>"},
		"post-content-md": {"Body"},
		"comment-status":  {"0"},
		"post-tags":       {" Go ", "", "Beego"},
	}
	post, err := parsePostForm(valid)
	if err != nil {
		t.Fatal(err)
	}
	if post.PostTitle != "A title" || post.PostSlug != "a-title" || post.CommentStatus != 0 || len(post.Tags) != 2 || post.Tags[0].TagName != "Go" {
		t.Fatalf("parsePostForm() = %#v", post)
	}

	withoutCommentStatus := cloneValues(valid)
	withoutCommentStatus.Del("comment-status")
	post, err = parsePostForm(withoutCommentStatus)
	if err != nil || post.CommentStatus != 1 {
		t.Fatalf("default comment status = %d, %v", post.CommentStatus, err)
	}

	tests := []struct {
		name   string
		change func(url.Values)
		want   error
	}{
		{name: "empty title", change: func(v url.Values) { v.Set("post-title", "") }, want: ErrPostFieldsRequired},
		{name: "empty slug", change: func(v url.Values) { v.Set("post-slug", "") }, want: ErrPostFieldsRequired},
		{name: "empty rendered content", change: func(v url.Values) { v.Set("post-content", "") }, want: ErrPostFieldsRequired},
		{name: "empty markdown", change: func(v url.Values) { v.Set("post-content-md", "") }, want: ErrPostFieldsRequired},
		{name: "numeric slug", change: func(v url.Values) { v.Set("post-slug", "123") }, want: ErrNumericPostSlug},
		{name: "bad comment status", change: func(v url.Values) { v.Set("comment-status", "bad") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			values := cloneValues(valid)
			tt.change(values)
			_, err := parsePostForm(values)
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if tt.want == nil && err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestEnsurePostOwner(t *testing.T) {
	t.Parallel()

	owner := &models.Author{AuthorId: 1}
	post := &models.Post{Author: owner}
	if err := ensurePostOwner(post, &models.Author{AuthorId: 1}); err != nil {
		t.Fatalf("owner rejected: %v", err)
	}
	for name, test := range map[string]struct {
		post *models.Post
		user *models.Author
	}{
		"nil post":    {user: owner},
		"nil author":  {post: &models.Post{}, user: owner},
		"nil user":    {post: post},
		"zero author": {post: &models.Post{Author: &models.Author{}}, user: owner},
		"other user":  {post: post, user: &models.Author{AuthorId: 2}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := ensurePostOwner(test.post, test.user); !errors.Is(err, ErrPostForbidden) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func cloneValues(values url.Values) url.Values {
	clone := make(url.Values, len(values))
	for key, value := range values {
		clone[key] = append([]string(nil), value...)
	}
	return clone
}
