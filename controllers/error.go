package controllers

import (
	"github.com/beego/beego/v2/server/web/pagination"
	"github.com/migege/milog/models"
)

type ErrorController struct {
	BaseController
}

func (this *ErrorController) Error404() {
	post_count, err := models.NewPostModel().Count("", "")
	if err != nil {
		panic(err)
	}
	paginator := pagination.SetPaginator(this.Ctx, this.postsPerPage, post_count)

	posts, err := models.NewPostModel().Offset("", nil, "-PostId", paginator.Offset(), this.postsPerPage, false, true, true)
	if err != nil {
		panic(err)
	}

	this.SetPostViews(posts)
	this.LoadSidebar([]string{"LatestComments", "MostPopular"})

	this.Data["Posts"] = posts
	this.Data["PageTitle"] = this.blogTitle
	this.Data["Content"] = "404 - 您要找的页面不见啦，不如看看其它内容吧"
	this.TplName = "404.tpl"
}
