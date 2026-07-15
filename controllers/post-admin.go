package controllers

import (
	"fmt"
	"strconv"
	"time"

	"github.com/beego/beego/v2/server/web/pagination"
	"github.com/migege/milog/models"
)

func (this *AdminController) AllPosts() {
	this.TplName = "admin-posts.tpl"
	this.Data["PageTitle"] = fmt.Sprintf("All Posts - %s - Admin - %s", this.loggedUser.DisplayName, this.blogTitle)

	post_count, err := models.NewPostModel().Count("", nil, true)
	if err != nil {
		panic(err)
	}
	paginator := pagination.SetPaginator(this.Ctx, this.postsPerPage, post_count)
	posts, _ := models.NewPostModel().Offset("", nil, "-PostId", paginator.Offset(), this.postsPerPage, true, false, true)
	this.Data["Posts"] = posts

	views := make(map[int]int)
	bot_views := make(map[int]int)
	for _, post := range posts {
		for _, view := range post.PostViews {
			if view.ViewedBy == "human" {
				views[post.PostId] = view.Views
			} else if view.ViewedBy == "bot" {
				bot_views[post.PostId] = view.Views
			}
		}
	}
	this.Data["Views"] = views
	this.Data["BotViews"] = bot_views
}

func (this *AdminController) PostNew() {
	this.TplName = "admin-post.tpl"
	tags, _ := models.NewTagModel().AllTags()
	this.Data["AllTags"] = tags
	this.Data["PageTitle"] = fmt.Sprintf("New Post - Admin - %s", this.blogTitle)
}

func (this *AdminController) DoPostNew() {
	input, err := this.Input()
	if err != nil {
		panic(err)
	}
	post, err := parsePostForm(input)
	if err != nil {
		panic(err)
	}
	post.Author = this.loggedUser
	_, err = models.NewPostModel().PostNew(post)
	if err != nil {
		panic(err)
	} else {
		this.Redirect(post.PostLink(), 302)
	}
}

func (this *AdminController) PostEdit() {
	this.TplName = "admin-post.tpl"
	id := this.Ctx.Input.Param(":id")
	post_id, _ := strconv.Atoi(id)

	post, err := models.NewPostModel().ById(post_id, true)
	if err != nil {
		panic(err)
	} else if err := ensurePostOwner(post, this.loggedUser); err != nil {
		this.Abort("403")
	}

	tags, _ := models.NewTagModel().AllTags()
	this.Data["Post"] = post
	this.Data["AllTags"] = tags
	this.Data["PageTitle"] = fmt.Sprintf("Editing Post: %s - %s", post.PostTitle, this.blogTitle)
}

func (this *AdminController) DoPostEdit() {
	input, err := this.Input()
	if err != nil {
		panic(err)
	}
	id := this.GetString("post-id")
	post_id, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	existing, err := models.NewPostModel().ById(post_id, true)
	if err != nil {
		panic(err)
	}
	if err := ensurePostOwner(existing, this.loggedUser); err != nil {
		this.Abort("403")
	}
	post, err := parsePostForm(input)
	if err != nil {
		panic(err)
	}
	post.PostId = post_id
	post.PostModifiedTime = time.Now().Format("2006-01-02 15:04:05")
	post.Author = existing.Author

	err = models.NewPostModel().PostEdit(post)
	if err != nil {
		panic(err)
	}
	this.Redirect(post.PostLink(), 302)
}

func (this *AdminController) PostDelete() {
	id := this.Ctx.Input.Param(":id")
	post_id, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	post, err := models.NewPostModel().ById(post_id, true)
	if err != nil {
		panic(err)
	}
	if err := ensurePostOwner(post, this.loggedUser); err != nil {
		this.Abort("403")
	}
	post.PostStatus = -1
	err = post.Update("PostStatus")
	if err != nil {
		panic(err)
	}
	this.Redirect("/admin", 302)
}

func (this *AdminController) PostRestore() {
	id := this.Ctx.Input.Param(":id")
	post_id, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	post, err := models.NewPostModel().ById(post_id, true)
	if err != nil {
		panic(err)
	}
	if err := ensurePostOwner(post, this.loggedUser); err != nil {
		this.Abort("403")
	}
	post.PostStatus = 0
	err = post.Update("PostStatus")
	if err != nil {
		panic(err)
	}
	this.Redirect("/admin", 302)
}
