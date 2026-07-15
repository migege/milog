package controllers

import (
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/migege/milog/models"
)

var (
	ErrPostFieldsRequired = errors.New("error: empty post title, slug or content")
	ErrNumericPostSlug    = errors.New("error: post slug should not be a number")
	ErrPostForbidden      = errors.New("error: can't modify another user's post")
)

func parsePostForm(input url.Values) (*models.Post, error) {
	post := models.NewPost()
	post.PostTitle = strings.TrimSpace(input.Get("post-title"))
	post.PostSlug = strings.TrimSpace(input.Get("post-slug"))
	post.PostContent = input.Get("post-content")
	post.PostContentMd = input.Get("post-content-md")

	if post.PostTitle == "" || post.PostSlug == "" || post.PostContent == "" || post.PostContentMd == "" {
		return nil, ErrPostFieldsRequired
	}
	if _, err := strconv.Atoi(post.PostSlug); err == nil {
		return nil, ErrNumericPostSlug
	}

	post.CommentStatus = 1
	if value := input.Get("comment-status"); value != "" {
		commentStatus, err := strconv.Atoi(value)
		if err != nil {
			return nil, err
		}
		post.CommentStatus = commentStatus
	}

	for _, name := range input["post-tags"] {
		name = strings.TrimSpace(name)
		if name != "" {
			post.Tags = append(post.Tags, &models.Tag{TagName: name})
		}
	}
	return post, nil
}

func ensurePostOwner(post *models.Post, user *models.Author) error {
	if post == nil || post.Author == nil || user == nil || post.Author.AuthorId == 0 || post.Author.AuthorId != user.AuthorId {
		return ErrPostForbidden
	}
	return nil
}
