package controllers

import (
	"fmt"

	"github.com/beego/beego/v2/server/web/pagination"
	"github.com/migege/milog/models"
)

type MainController struct {
	BaseController
}

func (this *MainController) Get() {
	post_count, err := models.NewPostModel().Count("", "")
	if err != nil {
		panic(err)
	}
	paginator := pagination.SetPaginator(this.Ctx, this.postsPerPage, post_count)

	posts, err := models.NewPostModel().Offset("", nil, "-PostId", paginator.Offset(), this.postsPerPage, false, true, true)
	if err != nil {
		panic(err)
	}
	this.Data["Posts"] = posts

	this.SetPostViews(posts)
	this.LoadSidebar([]string{"LatestComments", "MostPopular", "Links", "TagCloud"})

	this.Data["PageTitle"] = fmt.Sprintf("%s %s", this.blogTitle, this.blogDesc)
	this.TplName = "home.tpl"
}
