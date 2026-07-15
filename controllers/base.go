package controllers

import (
	"fmt"
	"net/url"
	"runtime"
	"time"

	"github.com/beego/beego/v2/server/web"
	"github.com/migege/milog/models"
)

type BaseController struct {
	web.Controller
	loggedUser   *models.Author
	startTime    time.Time
	blogTitle    string
	blogDesc     string
	blogURL      string
	postsPerPage int
}

func (this *BaseController) Prepare() {
	this.startTime = time.Now()
	if web.BConfig.WebConfig.EnableXSRF {
		this.Data["XSRFToken"] = this.XSRFToken()
	}

	options := models.NewOptionModel().Names(&[]string{
		models.OPTION_BLOG_TITLE,
		models.OPTION_BLOG_DESC,
		models.OPTION_BLOG_URL,
		models.OPTION_POSTS_PER_PAGE,
	})
	this.blogTitle = options[models.OPTION_BLOG_TITLE].OptionValue
	this.blogDesc = options[models.OPTION_BLOG_DESC].OptionValue
	this.blogURL = options[models.OPTION_BLOG_URL].OptionValue
	if this.postsPerPage, _ = options[models.OPTION_POSTS_PER_PAGE].GetInt(); this.postsPerPage < 1 {
		this.postsPerPage = 10
	}

	this.Data["BlogTitle"] = this.blogTitle
	this.Data["BlogDesc"] = this.blogDesc
	this.Data["BlogUrl"] = this.blogURL

	if u, err := url.Parse(this.blogURL); err == nil {
		this.Data["BlogHost"] = u.Host
	}

	logged_username := this.GetSession(SESS_NAME)
	if logged_username == nil {
		logged_username, res := this.GetSecureCookie(COOKIE_SECURE_KEY_USER, COOKIE_NAME_LOGGED_USER)
		if res == true {
			if logged_user, err := models.NewAuthorModel().ByName(fmt.Sprintf("%s", logged_username)); err == nil {
				this.SetSession(SESS_NAME, logged_username)
				this.Data["LoggedUser"] = logged_user
				this.loggedUser = logged_user
			}
		}
	} else {
		if logged_user, err := models.NewAuthorModel().ByName(fmt.Sprintf("%s", logged_username)); err == nil {
			this.Data["LoggedUser"] = logged_user
			this.loggedUser = logged_user
		}
	}

	this.Data["GoVersion"] = runtime.Version()
}

func (this *BaseController) Render() error {
	this.Data["Duration"] = time.Since(this.startTime).String()
	return this.Controller.Render()
}

func (this *BaseController) CheckLogged() {
	if this.loggedUser == nil {
		this.Redirect("/login", 302)
		this.StopRun()
	}
}

func (this *BaseController) SetPostViews(posts []*models.Post) {
	views := make(map[int]int)
	for _, post := range posts {
		for _, view := range post.PostViews {
			if view.ViewedBy == "human" {
				views[post.PostId] = view.Views
				break
			}
		}
	}
	this.Data["Views"] = views
}

func (this *BaseController) LoadSidebar(widgets []string) {
	for _, widget := range widgets {
		if widget == "LatestComments" {
			if latest_comments, err := models.NewCommentModel().Latest(10); err == nil {
				this.Data["LatestComments"] = latest_comments
			}
		} else if widget == "MostPopular" {
			if posts, err := models.NewPostModel().MostPopular(10); err == nil {
				this.Data["MostPopular"] = posts
			}
		} else if widget == "Links" {
			if links, err := models.NewLinkModel().AllLinks(); err == nil {
				this.Data["Links"] = links
			}
		} else if widget == "TagCloud" {
			if tags, err := models.NewTagModel().MostPopular(20); err == nil {
				this.Data["TagCloud"] = tags
			}
		}
	}
}
