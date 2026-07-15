package routers

import (
	"github.com/beego/beego/v2/server/web"
	"github.com/migege/milog/controllers"
)

func init() {
	// home
	web.Router("/", &controllers.MainController{})

	// feed
	web.Router("/rss", &controllers.FeedController{}, "get:RSS")
	web.Router("/feed", &controllers.FeedController{}, "get:RSS")

	// authors
	web.Router("/author/:name", &controllers.AuthorController{}, "get:ByName")
	web.Router("/author/:id:int", &controllers.AuthorController{}, "get:ById")

	// comments
	web.Router("/comments-add", &controllers.CommentController{}, "post:DoAddComment")

	// login/logout
	web.Router("/login", &controllers.LoginController{}, "get:Login")
	web.Router("/login", &controllers.LoginController{}, "post:DoLogin")
	web.Router("/logout", &controllers.LoginController{}, "post:Logout")

	// signup
	web.Router("/signup", &controllers.AuthorController{}, "get:Signup")

	// tags
	web.Router("/tag/:tag([\\w\\-]+)", &controllers.TagController{}, "get:ByName")

	// search
	web.Router("/search/:term", &controllers.SearchController{}, "get:Search")

	// posts
	web.Router("/post/:slug", &controllers.PostController{}, "get:BySlug")
	web.Router("/post/:id:int", &controllers.PostController{}, "get:ById")

	///////////////////////////////////////////////////////////////////
	// admin pages begin
	web.Router("/admin", &controllers.AdminController{})

	web.Router("/admin/options", &controllers.OptionController{}, "get:Basic")
	web.Router("/admin/option-edit", &controllers.OptionController{}, "post:DoEdit")

	web.Router("/admin/posts", &controllers.AdminController{}, "get:AllPosts")
	web.Router("/admin/post-new", &controllers.AdminController{}, "get:PostNew")
	web.Router("/admin/post-new", &controllers.AdminController{}, "post:DoPostNew")
	web.Router("/admin/post-edit/:id:int", &controllers.AdminController{}, "get:PostEdit")
	web.Router("/admin/post-edit", &controllers.AdminController{}, "post:DoPostEdit")
	web.Router("/admin/post-delete/:id:int", &controllers.AdminController{}, "post:PostDelete")
	web.Router("/admin/post-restore/:id:int", &controllers.AdminController{}, "post:PostRestore")
	// admin pages end
	///////////////////////////////////////////////////////////////////
}
