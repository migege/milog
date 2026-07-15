package models

import (
	"os"
	"sort"
	"testing"
	"time"
)

func TestConfigValuePrefersEnvironment(t *testing.T) {
	const key = "MILOG_TEST_CONFIG_VALUE"
	t.Cleanup(func() { _ = os.Unsetenv(key) })
	if err := os.Setenv(key, "from-environment"); err != nil {
		t.Fatal(err)
	}
	if got := configValue(key, "missing-key", "fallback"); got != "from-environment" {
		t.Fatalf("configValue() = %q", got)
	}
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	if got := configValue(key, "missing-key", "fallback"); got != "fallback" {
		t.Fatalf("configValue() fallback = %q", got)
	}
}

func TestModelMetadata(t *testing.T) {
	t.Parallel()

	if got := (&Author{}).TableName(); got != TABLE_NAME_AUTHOR {
		t.Fatalf("author table = %q", got)
	}
	if got := (&Comment{}).TableName(); got != TABLE_NAME_COMMENT {
		t.Fatalf("comment table = %q", got)
	}
	if got := (&Link{}).TableName(); got != TABLE_NAME_LINK {
		t.Fatalf("link table = %q", got)
	}
	if got := (&Option{}).TableName(); got != TABLE_NAME_OPTION {
		t.Fatalf("option table = %q", got)
	}
	if got := (&Post{}).TableName(); got != TABLE_NAME_POST {
		t.Fatalf("post table = %q", got)
	}
	if got := (&PostViews{}).TableName(); got != TABLE_NAME_POST_VIEWS {
		t.Fatalf("post views table = %q", got)
	}
	if got := (&Tag{}).TableName(); got != TABLE_NAME_TAG {
		t.Fatalf("tag table = %q", got)
	}
	if got := (&TagRelationship{}).TableName(); got != TABLE_NAME_TAG_RELATIONSHIP {
		t.Fatalf("tag relationship table = %q", got)
	}

	if got := (&PostViews{}).TableUnique(); len(got) != 1 || len(got[0]) != 2 || got[0][0] != "Post" || got[0][1] != "ViewedBy" {
		t.Fatalf("unexpected post views unique columns: %#v", got)
	}
	if got := (&TagRelationship{}).TableUnique(); len(got) != 1 || len(got[0]) != 2 || got[0][0] != "Post" || got[0][1] != "Tag" {
		t.Fatalf("unexpected tag relationship unique columns: %#v", got)
	}
}

func TestConstructors(t *testing.T) {
	t.Parallel()

	if NewAuthorModel() == nil || NewCommentModel() == nil || NewLinkModel() == nil || NewOptionModel() == nil || NewPostModel() == nil || NewSearchModel() == nil || NewTagModel() == nil {
		t.Fatal("model constructor returned nil")
	}
	if NewLink() == nil || NewTag() == nil || NewRSSChannel() == nil {
		t.Fatal("value constructor returned nil")
	}

	option := NewOption("site_name")
	if option.OptionName != "site_name" || option.OptionValue != "" || option.OptionDesc != "" {
		t.Fatalf("unexpected option: %#v", option)
	}
	option.OptionValue = "42"
	if got, err := option.GetInt(); err != nil || got != 42 {
		t.Fatalf("GetInt() = %d, %v", got, err)
	}
	option.OptionValue = "not-an-int"
	if _, err := option.GetInt(); err == nil {
		t.Fatal("GetInt accepted invalid input")
	}

	post := NewPost()
	if post.CommentStatus != 1 || post.PostTime == "" || post.PostModifiedTime == "" {
		t.Fatalf("unexpected post defaults: %#v", post)
	}
	if _, err := time.Parse("2006-01-02 15:04:05", post.PostTime); err != nil {
		t.Fatalf("invalid post time %q: %v", post.PostTime, err)
	}
	post.PostSlug = "hello-world"
	if got := post.PostLink(); got != "/post/hello-world" {
		t.Fatalf("PostLink() = %q", got)
	}
	post.PostContent = `<p>safe</p><script>alert(1)</script><a href="javascript:alert(2)" onclick="alert(3)">link</a>`
	if got := string(post.SafeContent()); got != `<p>safe</p>link` {
		t.Fatalf("SafeContent() = %q", got)
	}
}

func TestPostModelParseArgs(t *testing.T) {
	t.Parallel()

	m := NewPostModel()
	tests := []struct {
		name string
		args []interface{}
		want [3]bool
	}{
		{name: "defaults", want: [3]bool{false, true, false}},
		{name: "all explicit", args: []interface{}{true, false, true}, want: [3]bool{true, false, true}},
		{name: "wrong types ignored", args: []interface{}{1, "false", nil, true}, want: [3]bool{false, true, false}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := m.parseArgs(tt.args...)
			values := [3]bool{
				got["ignore_post_status"].(bool),
				got["load_tags"].(bool),
				got["load_views"].(bool),
			}
			if values != tt.want {
				t.Fatalf("parseArgs(%#v) = %#v, want %#v", tt.args, values, tt.want)
			}
		})
	}
}

func TestTagSlugFormatting(t *testing.T) {
	t.Parallel()

	tag := &Tag{TagName: "  Go   Web Framework  "}
	tag.formatSlug()
	if tag.TagName != "Go   Web Framework" || tag.TagSlug != "go-web-framework" {
		t.Fatalf("slug = %q", tag.TagSlug)
	}

	tags := normalizeTags([]*Tag{nil, {TagName: ""}, {TagName: " Go "}, {TagName: "go"}, {TagName: "Beego"}})
	if len(tags) != 2 || tags[0].TagSlug != "go" || tags[1].TagSlug != "beego" {
		t.Fatalf("normalizeTags() = %#v", tags)
	}
}

func TestRSSConstructors(t *testing.T) {
	t.Parallel()

	post := &Post{
		PostTitle:   "Title",
		PostSlug:    "title",
		PostContent: "Body",
		PostTime:    "2024-01-02 03:04:05",
	}
	item := NewRSSPost(post)
	if item.PostTitle != post.PostTitle || item.PostLink != "/post/title" || item.PostContent != post.PostContent || item.PostTime != "Tue, 02 Jan 2024 03:04:05 CST" {
		t.Fatalf("unexpected RSS item: %#v", item)
	}

	self := NewRSSSelf("https://example.test/rss")
	if self.Href != "https://example.test/rss" || self.Rel != "self" || self.Type != "application/rss+xml" {
		t.Fatalf("unexpected self link: %#v", self)
	}
	feed := NewRSSFeed()
	if feed.Version != "2.0" || feed.NS != "http://www.w3.org/2005/Atom" {
		t.Fatalf("unexpected feed: %#v", feed)
	}
}

func TestWeightedPostsSortDescendingAndStable(t *testing.T) {
	t.Parallel()

	weighted := WeightedPosts{
		{Post: &Post{PostId: 1}, Weight: 10},
		{Post: &Post{PostId: 2}, Weight: 30},
		{Post: &Post{PostId: 3}, Weight: 30},
	}
	if weighted.Len() != 3 {
		t.Fatalf("Len() = %d", weighted.Len())
	}
	weighted.Swap(0, 1)
	weighted.Swap(0, 1)
	sort.Stable(ByWeight{weighted})
	if got := []int{weighted[0].Post.PostId, weighted[1].Post.PostId, weighted[2].Post.PostId}; got[0] != 2 || got[1] != 3 || got[2] != 1 {
		t.Fatalf("unexpected order: %v", got)
	}
	if !(ByWeight{WeightedPosts{{Weight: 2}, {Weight: 1}}}).Less(0, 1) {
		t.Fatal("Less must order higher weights first")
	}
}
