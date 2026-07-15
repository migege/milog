package test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/migege/milog/models"
	"golang.org/x/crypto/bcrypt"
)

var xsrfInput = regexp.MustCompile(`name="_xsrf" value="([^"]+)"`)

func TestLoginLogoutAndXSRF(t *testing.T) {
	requireHTTPDatabase(t)
	seedSiteOptions(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("secret-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	author := &models.Author{
		AuthorName:     "admin",
		AuthorPassword: string(hash),
		AuthorMail:     "admin@example.test",
		AuthorUrl:      "https://example.test/admin",
		DisplayName:    "Admin",
	}
	if _, err := models.ORM().Insert(author); err != nil {
		t.Fatal(err)
	}

	loginPage := performRequest(t, http.MethodGet, "/login", nil, nil)
	if loginPage.Code != http.StatusOK {
		t.Fatalf("GET /login status = %d, body = %s", loginPage.Code, loginPage.Body.String())
	}
	match := xsrfInput.FindStringSubmatch(loginPage.Body.String())
	if len(match) != 2 || match[1] == "" {
		t.Fatalf("login page did not contain an XSRF token: %s", loginPage.Body.String())
	}
	token := match[1]
	cookies := loginPage.Result().Cookies()

	withoutToken := performRequest(t, http.MethodPost, "/login", strings.NewReader(url.Values{
		"log": {"admin"},
		"pwd": {"secret-password"},
	}.Encode()), cookies)
	if withoutToken.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST /login without token status = %d", withoutToken.Code)
	}

	login := performRequest(t, http.MethodPost, "/login", strings.NewReader(url.Values{
		"_xsrf": {token},
		"log":   {"admin"},
		"pwd":   {"secret-password"},
	}.Encode()), cookies)
	if login.Code != http.StatusOK {
		t.Fatalf("POST /login status = %d, body = %s", login.Code, login.Body.String())
	}
	var response struct {
		Code    int
		Message string
	}
	if err := json.Unmarshal(login.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Code != 0 {
		t.Fatalf("login response = %#v", response)
	}
	cookies = mergeCookies(cookies, login.Result().Cookies())

	wrongPassword := performRequest(t, http.MethodPost, "/login", strings.NewReader(url.Values{
		"_xsrf": {token},
		"log":   {"admin"},
		"pwd":   {"wrong"},
	}.Encode()), cookies)
	if err := json.Unmarshal(wrongPassword.Body.Bytes(), &response); err != nil || response.Code != 1 {
		t.Fatalf("wrong-password response = %s, %v", wrongPassword.Body.String(), err)
	}

	logoutGet := performRequest(t, http.MethodGet, "/logout", nil, cookies)
	if logoutGet.Code < 400 {
		t.Fatalf("GET /logout unexpectedly changed state: status %d", logoutGet.Code)
	}
	logout := performRequest(t, http.MethodPost, "/logout", strings.NewReader(url.Values{"_xsrf": {token}}.Encode()), cookies)
	if logout.Code != http.StatusOK {
		t.Fatalf("POST /logout status = %d, body = %s", logout.Code, logout.Body.String())
	}
}

func TestMutatingPostRoutesRejectGET(t *testing.T) {
	requireHTTPDatabase(t)
	seedSiteOptions(t)
	for _, path := range []string{"/admin/post-delete/1", "/admin/post-restore/1"} {
		t.Run(path, func(t *testing.T) {
			response := performRequest(t, http.MethodGet, path, nil, nil)
			if response.Code < 400 {
				t.Fatalf("GET %s status = %d", path, response.Code)
			}
		})
	}
}

func TestPublicPages(t *testing.T) {
	requireHTTPDatabase(t)
	seedSiteOptions(t)
	author := seedAuthor(t, "writer", "password")
	if _, err := models.ORM().Insert(&models.Link{LinkText: "Friend", LinkUrl: "https://friend.test", LinkRank: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := models.ORM().Insert(&models.Option{OptionName: models.OPTION_COMMENT_DEFAULT_STATUS, OptionValue: "1"}); err != nil {
		t.Fatal(err)
	}
	post := models.NewPost()
	post.PostTitle = "Public post"
	post.PostSlug = "public-post"
	post.PostContent = "<p>Public body</p>"
	post.PostContentMd = "Public body"
	post.Author = author
	post.Tags = []*models.Tag{{TagName: "Go"}}
	if _, err := models.NewPostModel().PostNew(post); err != nil {
		t.Fatal(err)
	}
	comment := models.NewComment()
	comment.CommentContent = "A comment"
	comment.Post = post
	if _, err := models.NewCommentModel().AddComment(comment); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path       string
		wantStatus int
		contains   string
	}{
		{path: "/", wantStatus: http.StatusOK, contains: "Public post"},
		{path: "/post/public-post", wantStatus: http.StatusOK, contains: "Public body"},
		{path: "/post/" + stringID(post.PostId), wantStatus: http.StatusMovedPermanently},
		{path: "/author/" + stringID(author.AuthorId), wantStatus: http.StatusMovedPermanently},
		{path: "/author/writer", wantStatus: http.StatusOK, contains: "Public post"},
		{path: "/tag/go", wantStatus: http.StatusOK, contains: "Public post"},
		{path: "/rss", wantStatus: http.StatusOK, contains: "Public post"},
		{path: "/feed", wantStatus: http.StatusOK, contains: "Public post"},
		{path: "/signup", wantStatus: http.StatusOK, contains: "Sign Up"},
		{path: "/search/no-result", wantStatus: http.StatusOK, contains: "Search"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			response := performRequest(t, http.MethodGet, tt.path, nil, nil)
			if response.Code != tt.wantStatus {
				t.Fatalf("GET %s status = %d, want %d, body = %s", tt.path, response.Code, tt.wantStatus, response.Body.String())
			}
			if tt.contains != "" && !strings.Contains(response.Body.String(), tt.contains) {
				t.Fatalf("GET %s body does not contain %q", tt.path, tt.contains)
			}
		})
	}
}

func TestAdminPagesAndPostMutations(t *testing.T) {
	requireHTTPDatabase(t)
	seedSiteOptions(t)
	owner := seedAuthor(t, "owner", "owner-password")
	post := models.NewPost()
	post.PostTitle = "Owned post"
	post.PostSlug = "owned-post"
	post.PostContent = "<p>Owned</p>"
	post.PostContentMd = "Owned"
	post.Author = owner
	if _, err := models.NewPostModel().PostNew(post); err != nil {
		t.Fatal(err)
	}
	token, cookies := loginAs(t, owner.AuthorName, "owner-password")

	for _, path := range []string{
		"/admin",
		"/admin/posts",
		"/admin/post-new",
		"/admin/post-edit/" + stringID(post.PostId),
		"/admin/options",
	} {
		response := performRequest(t, http.MethodGet, path, nil, cookies)
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, body = %s", path, response.Code, response.Body.String())
		}
	}

	optionEdit := performRequest(t, http.MethodPost, "/admin/option-edit", strings.NewReader(url.Values{
		"_xsrf":                  {token},
		models.OPTION_BLOG_TITLE: {"Updated title"},
	}.Encode()), cookies)
	if optionEdit.Code != http.StatusFound {
		t.Fatalf("option edit status = %d", optionEdit.Code)
	}
	if got := models.NewOptionModel().Name(models.OPTION_BLOG_TITLE).OptionValue; got != "Updated title" {
		t.Fatalf("updated title = %q", got)
	}

	newPost := performRequest(t, http.MethodPost, "/admin/post-new", strings.NewReader(validPostValues(token, "new-post", "New post").Encode()), cookies)
	if newPost.Code != http.StatusFound {
		t.Fatalf("new post status = %d, body = %s", newPost.Code, newPost.Body.String())
	}
	created, err := models.NewPostModel().BySlug("new-post")
	if err != nil || created.Author.AuthorId != owner.AuthorId {
		t.Fatalf("created post = %#v, %v", created, err)
	}

	editValues := validPostValues(token, "edited-post", "Edited post")
	editValues.Set("post-id", stringID(post.PostId))
	edit := performRequest(t, http.MethodPost, "/admin/post-edit", strings.NewReader(editValues.Encode()), cookies)
	if edit.Code != http.StatusFound {
		t.Fatalf("edit post status = %d, body = %s", edit.Code, edit.Body.String())
	}
	if _, err := models.NewPostModel().BySlug("edited-post"); err != nil {
		t.Fatalf("edited post missing: %v", err)
	}

	deleted := performRequest(t, http.MethodPost, "/admin/post-delete/"+stringID(post.PostId), strings.NewReader(url.Values{"_xsrf": {token}}.Encode()), cookies)
	if deleted.Code != http.StatusFound {
		t.Fatalf("delete status = %d", deleted.Code)
	}
	deletedPost, err := models.NewPostModel().ById(post.PostId, true)
	if err != nil || deletedPost.PostStatus != -1 {
		t.Fatalf("deleted post = %#v, %v", deletedPost, err)
	}
	restored := performRequest(t, http.MethodPost, "/admin/post-restore/"+stringID(post.PostId), strings.NewReader(url.Values{"_xsrf": {token}}.Encode()), cookies)
	if restored.Code != http.StatusFound {
		t.Fatalf("restore status = %d", restored.Code)
	}
	restoredPost, err := models.NewPostModel().ById(post.PostId)
	if err != nil || restoredPost.PostStatus != 0 {
		t.Fatalf("restored post = %#v, %v", restoredPost, err)
	}
}

func TestAdminCannotEditAnotherAuthorsPost(t *testing.T) {
	requireHTTPDatabase(t)
	seedSiteOptions(t)
	owner := seedAuthor(t, "owner", "owner-password")
	intruder := seedAuthor(t, "intruder", "intruder-password")
	post := models.NewPost()
	post.PostTitle = "Owned"
	post.PostSlug = "owned"
	post.PostContent = "<p>Owned</p>"
	post.PostContentMd = "Owned"
	post.Author = owner
	if _, err := models.NewPostModel().PostNew(post); err != nil {
		t.Fatal(err)
	}
	token, cookies := loginAs(t, intruder.AuthorName, "intruder-password")
	values := validPostValues(token, "stolen", "Stolen")
	values.Set("post-id", stringID(post.PostId))
	response := performRequest(t, http.MethodPost, "/admin/post-edit", strings.NewReader(values.Encode()), cookies)
	if response.Code != http.StatusForbidden {
		t.Fatalf("cross-author edit status = %d", response.Code)
	}
	unchanged, err := models.NewPostModel().ById(post.PostId)
	if err != nil || unchanged.PostSlug != "owned" {
		t.Fatalf("post changed after forbidden edit: %#v, %v", unchanged, err)
	}
}

func requireHTTPDatabase(t *testing.T) {
	t.Helper()
	if testing.Short() || !integrationHTTPDatabase {
		t.Skip("HTTP database test unavailable")
	}
	resetHTTPDatabase(t)
}

func resetHTTPDatabase(t *testing.T) {
	t.Helper()
	o := models.ORM()
	if _, err := o.Raw("SET FOREIGN_KEY_CHECKS = 0").Exec(); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{
		models.TABLE_NAME_TAG_RELATIONSHIP,
		models.TABLE_NAME_POST_VIEWS,
		models.TABLE_NAME_COMMENT,
		models.TABLE_NAME_POST,
		models.TABLE_NAME_TAG,
		models.TABLE_NAME_LINK,
		models.TABLE_NAME_OPTION,
		models.TABLE_NAME_AUTHOR,
	} {
		if _, err := o.Raw("TRUNCATE TABLE " + table).Exec(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := o.Raw("SET FOREIGN_KEY_CHECKS = 1").Exec(); err != nil {
		t.Fatal(err)
	}
}

func seedSiteOptions(t *testing.T) {
	t.Helper()
	options := []*models.Option{
		{OptionName: models.OPTION_BLOG_TITLE, OptionValue: "MILog"},
		{OptionName: models.OPTION_BLOG_DESC, OptionValue: "Test blog"},
		{OptionName: models.OPTION_BLOG_URL, OptionValue: "https://example.test"},
		{OptionName: models.OPTION_POSTS_PER_PAGE, OptionValue: "10"},
	}
	if _, err := models.ORM().InsertMulti(len(options), options); err != nil {
		t.Fatal(err)
	}
}

func seedAuthor(t *testing.T, name, password string) *models.Author {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	author := &models.Author{
		AuthorName:     name,
		AuthorPassword: string(hash),
		AuthorMail:     name + "@example.test",
		AuthorUrl:      "https://example.test/" + name,
		DisplayName:    strings.ToUpper(name[:1]) + name[1:],
	}
	if _, err := models.ORM().Insert(author); err != nil {
		t.Fatal(err)
	}
	return author
}

func loginAs(t *testing.T, username, password string) (string, []*http.Cookie) {
	t.Helper()
	page := performRequest(t, http.MethodGet, "/login", nil, nil)
	match := xsrfInput.FindStringSubmatch(page.Body.String())
	if page.Code != http.StatusOK || len(match) != 2 {
		t.Fatalf("prepare login status = %d, body = %s", page.Code, page.Body.String())
	}
	token := match[1]
	cookies := page.Result().Cookies()
	response := performRequest(t, http.MethodPost, "/login", strings.NewReader(url.Values{
		"_xsrf": {token},
		"log":   {username},
		"pwd":   {password},
	}.Encode()), cookies)
	var result struct{ Code int }
	decodeErr := json.Unmarshal(response.Body.Bytes(), &result)
	if response.Code != http.StatusOK || decodeErr != nil || result.Code != 0 {
		t.Fatalf("login status = %d, body = %s", response.Code, response.Body.String())
	}
	return token, mergeCookies(cookies, response.Result().Cookies())
}

func validPostValues(token, slug, title string) url.Values {
	return url.Values{
		"_xsrf":           {token},
		"post-title":      {title},
		"post-slug":       {slug},
		"post-content":    {"<p>" + title + "</p>"},
		"post-content-md": {title},
		"post-tags":       {"Go", "Beego"},
	}
}

func stringID(id int) string {
	return strconv.Itoa(id)
}

func performRequest(t *testing.T, method, path string, body io.Reader, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, body)
	if body != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	web.BeeApp.Handlers.ServeHTTP(response, request)
	return response
}

func mergeCookies(existing, updates []*http.Cookie) []*http.Cookie {
	byName := make(map[string]*http.Cookie, len(existing)+len(updates))
	for _, cookie := range existing {
		byName[cookie.Name] = cookie
	}
	for _, cookie := range updates {
		byName[cookie.Name] = cookie
	}
	merged := make([]*http.Cookie, 0, len(byName))
	for _, cookie := range byName {
		merged = append(merged, cookie)
	}
	return merged
}
