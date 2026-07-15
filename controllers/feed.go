package controllers

import (
	"time"

	"github.com/migege/milog/models"
)

type FeedController struct {
	BaseController
}

func (this *FeedController) RSS() {
	posts, err := models.NewPostModel().Offset("", nil, "-PostId", 0, 10)
	if err != nil {
		panic(err)
	}
	var rss_posts []*models.RSSPost
	for _, post := range posts {
		rss_post := models.NewRSSPost(post)
		rss_post.PostLink = this.blogURL + rss_post.PostLink
		rss_post.GUID = rss_post.PostLink
		rss_posts = append(rss_posts, rss_post)
	}
	rss := models.NewRSSFeed()
	channel := models.NewRSSChannel()
	channel.PubDate = time.Now().Format("Mon, 02 Jan 2006 15:04:05 MST")
	channel.ChannelTitle = this.blogTitle
	channel.ChannelLink = this.blogURL
	channel.ChannelDesc = this.blogDesc
	channel.RSSPosts = rss_posts
	channel.Self = models.NewRSSSelf(this.blogURL + "/rss")
	rss.Channel = channel

	this.Data["xml"] = rss
	this.ServeXML()
}
