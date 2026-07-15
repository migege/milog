package controllers

import (
	"testing"

	"github.com/migege/milog/models"
)

func TestSetPostViews(t *testing.T) {
	t.Parallel()

	c := &BaseController{}
	c.Data = make(map[interface{}]interface{})
	c.SetPostViews([]*models.Post{
		{PostId: 1, PostViews: []*models.PostViews{{ViewedBy: "bot", Views: 9}, {ViewedBy: "human", Views: 4}, {ViewedBy: "human", Views: 8}}},
		{PostId: 2, PostViews: []*models.PostViews{{ViewedBy: "bot", Views: 3}}},
	})

	views, ok := c.Data["Views"].(map[int]int)
	if !ok {
		t.Fatalf("Views has type %T", c.Data["Views"])
	}
	if len(views) != 1 || views[1] != 4 {
		t.Fatalf("unexpected views: %#v", views)
	}
}
