package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	webcontext "github.com/beego/beego/v2/server/web/context"
	"github.com/migege/milog/models"
	"github.com/migege/milog/plugins"
)

func TestDoAddCommentRejectsFailedCaptcha(t *testing.T) {
	setCaptchaVerifier(t, func(*http.Request) bool { return false })
	controller := newCommentController(t, url.Values{"comment": {"hello"}})
	assertPanicError(t, "error: human test", controller.DoAddComment)
}

func TestDoAddCommentRejectsEmptyContent(t *testing.T) {
	setCaptchaVerifier(t, func(*http.Request) bool { return true })
	controller := newCommentController(t, url.Values{})
	assertPanicError(t, "error: empty comment", controller.DoAddComment)
}

func TestDoAddCommentStopsOnInvalidPostID(t *testing.T) {
	setCaptchaVerifier(t, func(*http.Request) bool { return true })
	controller := newCommentController(t, url.Values{
		"comment": {"hello"},
		"post_id": {"not-an-id"},
	})
	defer func() {
		if recover() == nil {
			t.Fatal("expected StopRun to interrupt the request")
		}
	}()
	controller.DoAddComment()
}

func TestDoAddCommentSuccess(t *testing.T) {
	if !controllerIntegrationDatabase {
		t.Skip("set MILOG_TEST_DATABASE=1 and provide the Compose database")
	}
	setCaptchaVerifier(t, func(*http.Request) bool { return true })

	tests := []struct {
		name       string
		loggedIn   bool
		wantAuthor string
	}{
		{name: "anonymous", wantAuthor: "Guest"},
		{name: "logged in", loggedIn: true, wantAuthor: "Writer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			post, author := seedCommentTestData(t)
			controller, response := newCommentControllerWithResponse(t, url.Values{
				"comment":             {"A useful comment"},
				"post_id":             {strconv.Itoa(post.PostId)},
				"comment_parent_id":   {"2"},
				"comment_author":      {"Guest"},
				"comment_author_mail": {"guest@example.test"},
				"comment_author_url":  {"https://guest.example.test"},
			})
			if tt.loggedIn {
				controller.loggedUser = author
			}
			controller.DoAddComment()
			var result struct{ Code int }
			decodeErr := json.Unmarshal(response.Body.Bytes(), &result)
			if response.Code != http.StatusOK || decodeErr != nil || result.Code != 0 {
				t.Fatalf("response = %d, %s", response.Code, response.Body.String())
			}
			comments := models.NewCommentModel().ByPostId(post.PostId, "CommentId")
			if len(comments) != 1 || comments[0].CommentAuthor != tt.wantAuthor || comments[0].CommentParentId != 2 {
				t.Fatalf("stored comments = %#v", comments)
			}
			storedPost, err := models.NewPostModel().ById(post.PostId)
			if err != nil || storedPost.CommentCount != 1 {
				t.Fatalf("comment count = %d, %v", storedPost.CommentCount, err)
			}
			if !tt.loggedIn && len(response.Result().Cookies()) < 3 {
				t.Fatalf("anonymous author cookies = %#v", response.Result().Cookies())
			}
		})
	}
}

func TestDoAddCommentPropagatesPluginError(t *testing.T) {
	setCaptchaVerifier(t, func(*http.Request) bool { return true })
	previousHooks := plugins.Hooks
	plugins.Hooks = plugins.NewHooksHolder()
	if err := plugins.Hooks.AddHook("PreComment", "reject"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { plugins.Hooks = previousHooks })
	controller := newCommentController(t, url.Values{
		"comment": {"hello"},
		"post_id": {"1"},
	})
	assertPanicError(t, "Python is missing", controller.DoAddComment)
}

func newCommentController(t *testing.T, values url.Values) *CommentController {
	t.Helper()
	controller, _ := newCommentControllerWithResponse(t, values)
	return controller
}

func newCommentControllerWithResponse(t *testing.T, values url.Values) (*CommentController, *httptest.ResponseRecorder) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/comments-add", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	ctx := webcontext.NewContext()
	ctx.Reset(response, request)
	controller := &CommentController{}
	controller.Init(ctx, "CommentController", "DoAddComment", controller)
	return controller, response
}

func seedCommentTestData(t *testing.T) (*models.Post, *models.Author) {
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
	author := &models.Author{
		AuthorName:     "writer",
		AuthorPassword: "unused-in-this-test",
		AuthorMail:     "writer@example.test",
		AuthorUrl:      "https://writer.example.test",
		DisplayName:    "Writer",
	}
	if _, err := o.Insert(author); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Insert(&models.Option{OptionName: models.OPTION_COMMENT_DEFAULT_STATUS, OptionValue: "1"}); err != nil {
		t.Fatal(err)
	}
	post := models.NewPost()
	post.PostTitle = "Post"
	post.PostSlug = "post"
	post.PostContent = "<p>Post</p>"
	post.PostContentMd = "Post"
	post.Author = author
	if _, err := models.NewPostModel().PostNew(post); err != nil {
		t.Fatal(err)
	}
	return post, author
}

func setCaptchaVerifier(t *testing.T, verifier func(*http.Request) bool) {
	t.Helper()
	previous := verifyCaptcha
	verifyCaptcha = verifier
	t.Cleanup(func() { verifyCaptcha = previous })
}

func assertPanicError(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		value := recover()
		err, ok := value.(error)
		if !ok || err.Error() != want {
			t.Fatalf("panic = %#v, want %q", value, want)
		}
	}()
	fn()
}
