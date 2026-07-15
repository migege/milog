package models

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/beego/beego/v2/client/orm"
	"golang.org/x/crypto/bcrypt"
)

var integrationDatabase bool

func TestMain(m *testing.M) {
	integrationDatabase = os.Getenv("MILOG_TEST_DATABASE") == "1"
	if integrationDatabase {
		_ = ORM()
		if err := orm.RunSyncdb("default", true, false); err != nil {
			fmt.Fprintf(os.Stderr, "prepare integration database: %v\n", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func requireIntegrationDatabase(t *testing.T) {
	t.Helper()
	if !integrationDatabase {
		t.Skip("set MILOG_TEST_DATABASE=1 and provide the Compose database")
	}
	resetDatabase(t)
}

func resetDatabase(t *testing.T) {
	t.Helper()
	o := ORM()
	if _, err := o.Raw("SET FOREIGN_KEY_CHECKS = 0").Exec(); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{
		TABLE_NAME_TAG_RELATIONSHIP,
		TABLE_NAME_POST_VIEWS,
		TABLE_NAME_COMMENT,
		TABLE_NAME_POST,
		TABLE_NAME_TAG,
		TABLE_NAME_LINK,
		TABLE_NAME_OPTION,
		TABLE_NAME_AUTHOR,
	} {
		if _, err := o.Raw("TRUNCATE TABLE " + table).Exec(); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
	if _, err := o.Raw("SET FOREIGN_KEY_CHECKS = 1").Exec(); err != nil {
		t.Fatal(err)
	}
}

func insertAuthor(t *testing.T, name string) *Author {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	author := &Author{
		AuthorName:     name,
		AuthorPassword: string(hash),
		AuthorMail:     name + "@example.test",
		AuthorUrl:      "https://example.test/" + name,
		DisplayName:    "Display " + name,
	}
	if _, err := ORM().Insert(author); err != nil {
		t.Fatalf("insert author: %v", err)
	}
	return author
}

func TestAuthorQueriesAndPasswordValidation(t *testing.T) {
	requireIntegrationDatabase(t)
	author := insertAuthor(t, "alice")
	model := NewAuthorModel()

	byID, err := model.ById(author.AuthorId)
	if err != nil || byID.AuthorName != author.AuthorName {
		t.Fatalf("ById() = %#v, %v", byID, err)
	}
	byName, err := model.ByName(author.AuthorName)
	if err != nil || byName.AuthorId != author.AuthorId {
		t.Fatalf("ByName() = %#v, %v", byName, err)
	}
	if _, err := model.ById(author.AuthorId + 100); err == nil {
		t.Fatal("ById accepted a missing author")
	}

	if err := model.Validate(author.AuthorName, "correct horse battery staple"); err != nil {
		t.Fatalf("Validate rejected valid password: %v", err)
	}
	if err := model.Validate("missing", "correct horse battery staple"); err != ErrWrongUserOrPass {
		t.Fatalf("missing user error = %v", err)
	}
	if err := model.Validate(author.AuthorName, "wrong"); err != ErrWrongUserOrPass {
		t.Fatalf("wrong password error = %v", err)
	}
}

func TestOptionsAndCommentDefaults(t *testing.T) {
	requireIntegrationDatabase(t)
	o := ORM()
	options := []*Option{
		{OptionName: OPTION_BLOG_TITLE, OptionValue: "MILog"},
		{OptionName: OPTION_COMMENT_DEFAULT_STATUS, OptionValue: "1"},
	}
	if _, err := o.InsertMulti(len(options), options); err != nil {
		t.Fatal(err)
	}

	model := NewOptionModel()
	if got := model.Name(OPTION_BLOG_TITLE); got.OptionValue != "MILog" {
		t.Fatalf("Name() = %#v", got)
	}
	names := []string{OPTION_BLOG_TITLE, OPTION_BLOG_DESC}
	got := model.Names(&names)
	if got[OPTION_BLOG_TITLE].OptionValue != "MILog" || got[OPTION_BLOG_DESC].OptionName != OPTION_BLOG_DESC {
		t.Fatalf("Names() = %#v", got)
	}
	if err := model.Save(url.Values{
		OPTION_BLOG_TITLE: {"Updated"},
		OPTION_BLOG_DESC:  {""},
	}); err != nil {
		t.Fatal(err)
	}
	if got := model.Name(OPTION_BLOG_TITLE).OptionValue; got != "Updated" {
		t.Fatalf("saved title = %q", got)
	}

	comment := NewComment()
	if comment.CommentStatus != COMMENT_STATUS_APPROVED || comment.CommentAuthor != "anonymous" {
		t.Fatalf("unexpected comment defaults: %#v", comment)
	}
	if _, err := o.QueryTable(TABLE_NAME_OPTION).Filter("OptionName", OPTION_COMMENT_DEFAULT_STATUS).Update(orm.Params{"OptionValue": "invalid"}); err != nil {
		t.Fatal(err)
	}
	if got := NewComment().CommentStatus; got != COMMENT_STATUS_NEW {
		t.Fatalf("invalid default status = %d", got)
	}
}

func TestPostTagViewAndCommentLifecycle(t *testing.T) {
	requireIntegrationDatabase(t)
	author := insertAuthor(t, "writer")
	if _, err := ORM().Insert(&Option{OptionName: OPTION_COMMENT_DEFAULT_STATUS, OptionValue: "1"}); err != nil {
		t.Fatal(err)
	}

	post := NewPost()
	post.PostTitle = "First post"
	post.PostSlug = "first-post"
	post.PostContent = "<p>First</p>"
	post.PostContentMd = "First"
	post.Author = author
	post.Tags = []*Tag{{TagName: "Go Lang"}, nil, {TagName: "Testing"}}
	postID, err := NewPostModel().PostNew(post)
	if err != nil || postID == 0 {
		t.Fatalf("PostNew() = %d, %v", postID, err)
	}

	postModel := NewPostModel()
	if count, err := postModel.Count("", nil); err != nil || count != 1 {
		t.Fatalf("Count() = %d, %v", count, err)
	}
	byID, err := postModel.ById(post.PostId)
	if err != nil || byID.PostSlug != post.PostSlug || len(byID.Tags) != 2 {
		t.Fatalf("ById() = %#v, %v", byID, err)
	}
	bySlug, err := postModel.BySlug(post.PostSlug)
	if err != nil || bySlug.PostId != post.PostId {
		t.Fatalf("BySlug() = %#v, %v", bySlug, err)
	}
	byAuthor, err := postModel.ByAuthorId(author.AuthorId, "-PostId", 0, 10)
	if err != nil || len(byAuthor) != 1 {
		t.Fatalf("ByAuthorId() = %#v, %v", byAuthor, err)
	}
	byTag, err := postModel.ByTagName("go-lang", "-PostId", 0, 10)
	if err != nil || len(byTag) != 1 {
		t.Fatalf("ByTagName() = %#v, %v", byTag, err)
	}
	if _, err := postModel.ByTagName("missing", "-PostId", 0, 10); err == nil {
		t.Fatal("ByTagName accepted a missing tag")
	}
	if _, err := postModel.ById(post.PostId + 100); err == nil {
		t.Fatal("ById accepted a missing post")
	}
	if _, err := postModel.BySlug("missing"); err == nil {
		t.Fatal("BySlug accepted a missing post")
	}
	if posts, err := postModel.IdIn([]int{post.PostId}, false, false, false); err != nil || len(posts) != 1 || len(posts[0].Tags) != 0 {
		t.Fatalf("IdIn() = %#v, %v", posts, err)
	}

	if err := postModel.ViewedBy(post.PostId, "human"); err != nil {
		t.Fatal(err)
	}
	if err := postModel.ViewedBy(post.PostId, "human"); err != nil {
		t.Fatal(err)
	}
	if err := postModel.ViewedBy(post.PostId, "bot"); err != nil {
		t.Fatal(err)
	}
	popular, err := postModel.MostPopular(10)
	if err != nil || len(popular) != 1 || popular[0].Views != 2 || popular[0].Post.PostId != post.PostId {
		t.Fatalf("MostPopular() = %#v, %v", popular, err)
	}

	tagModel := NewTagModel()
	if err := tagModel.AddTags([]*Tag{{TagName: "Database"}}); err != nil {
		t.Fatalf("AddTags() error: %v", err)
	}
	if tag, err := tagModel.BySlug("go-lang"); err != nil || tag.TagName != "Go Lang" {
		t.Fatalf("BySlug() = %#v, %v", tag, err)
	}
	if tags, err := tagModel.AllTags(); err != nil || len(tags) != 3 {
		t.Fatalf("AllTags() = %#v, %v", tags, err)
	}
	counts, err := tagModel.MostPopular(10)
	if err != nil || len(counts) != 2 {
		t.Fatalf("tag MostPopular() = %#v, %v", counts, err)
	}
	sort.Slice(counts, func(i, j int) bool { return counts[i].TagSlug < counts[j].TagSlug })
	if counts[0].Counts != 1 || counts[1].Counts != 1 {
		t.Fatalf("tag counts = %#v", counts)
	}

	comment := NewComment()
	comment.CommentContent = "Hello"
	comment.Post = post
	commentID, err := NewCommentModel().AddComment(comment)
	if err != nil || commentID == 0 {
		t.Fatalf("AddComment() = %d, %v", commentID, err)
	}
	commentModel := NewCommentModel()
	if got := commentModel.ById(comment.CommentId); got.CommentContent != "Hello" {
		t.Fatalf("ById() = %#v", got)
	}
	if got := commentModel.ByPostId(post.PostId, "-CommentId"); len(got) != 1 || got[0].CommentId != comment.CommentId {
		t.Fatalf("ByPostId() = %#v", got)
	}
	if got, err := commentModel.Latest(10); err != nil || len(got) != 1 {
		t.Fatalf("Latest() = %#v, %v", got, err)
	}
	refreshed, err := postModel.ById(post.PostId)
	if err != nil || refreshed.CommentCount != 1 {
		t.Fatalf("comment count = %d, %v", refreshed.CommentCount, err)
	}

	post.PostTitle = "Edited"
	post.PostSlug = "edited"
	post.PostModifiedTime = time.Now().Format("2006-01-02 15:04:05")
	post.Tags = []*Tag{{TagName: "Beego"}}
	if err := postModel.PostEdit(post); err != nil {
		t.Fatal(err)
	}
	edited, err := postModel.BySlug("edited")
	if err != nil || edited.PostTitle != "Edited" || len(edited.Tags) != 1 || edited.Tags[0].TagSlug != "beego" {
		t.Fatalf("edited post = %#v, %v", edited, err)
	}
	edited.PostStatus = -1
	if err := edited.Update("PostStatus"); err != nil {
		t.Fatal(err)
	}
	if count, err := postModel.Count("", nil); err != nil || count != 0 {
		t.Fatalf("published count = %d, %v", count, err)
	}
	if count, err := postModel.Count("", nil, true); err != nil || count != 1 {
		t.Fatalf("all count = %d, %v", count, err)
	}
}

func TestLinksOrderedByRank(t *testing.T) {
	requireIntegrationDatabase(t)
	links := []*Link{
		{LinkText: "Second", LinkUrl: "https://second.test", LinkRank: 20},
		{LinkText: "First", LinkUrl: "https://first.test", LinkRank: 10},
	}
	if _, err := ORM().InsertMulti(len(links), links); err != nil {
		t.Fatal(err)
	}
	got, err := NewLinkModel().AllLinks()
	if err != nil || len(got) != 2 || got[0].LinkText != "First" || got[1].LinkText != "Second" {
		t.Fatalf("AllLinks() = %#v, %v", got, err)
	}
}

func TestBeegoV2MigrationUpgradesProductionLegacySchemaAndIsIdempotent(t *testing.T) {
	requireIntegrationDatabase(t)

	database, err := sql.Open("mysql", fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s",
		configValue("MILOG_DB_USER", "mysqluser", ""),
		configValue("MILOG_DB_PASSWORD", "mysqlpass", ""),
		configValue("MILOG_DB_HOST", "mysqlhost", ""),
		configValue("MILOG_DB_PORT", "mysqlport", ""),
		configValue("MILOG_DB_NAME", "mysqldb", ""),
		configValue("MILOG_DB_CHARSET", "mysqlcharset", "utf8mb4"),
	))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	connection, err := database.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()

	for _, statement := range []string{
		"SET SESSION sql_mode = ''",
		"ALTER TABLE t_authors MODIFY COLUMN author_registered_time DATETIME NOT NULL DEFAULT '0000-00-00 00:00:00'",
		"ALTER TABLE t_authors MODIFY COLUMN author_password VARCHAR(64) NOT NULL",
		"SET SESSION sql_mode = 'STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION'",
		"DROP TABLE t_post_views",
		`CREATE TABLE t_post_views (
            post_id INT UNSIGNED NOT NULL DEFAULT 0,
            viewed_by VARCHAR(16) NOT NULL DEFAULT '',
            views INT UNSIGNED NOT NULL DEFAULT 0,
            last_view TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
            UNIQUE KEY uk_post_id_viewed_by (post_id, viewed_by)
        ) ENGINE=InnoDB`,
		"INSERT INTO t_post_views (post_id, viewed_by, views) VALUES (7, 'human', 3), (7, 'bot', 2)",
	} {
		if _, err := connection.ExecContext(context.Background(), statement); err != nil {
			t.Fatalf("prepare legacy schema with %q: %v", statement, err)
		}
	}

	migrationPath := filepath.Join("..", "migrations", "20260715_beego_v2.sql")
	applyMigration := func() {
		t.Helper()
		contents, err := os.ReadFile(migrationPath)
		if err != nil {
			t.Fatal(err)
		}
		for _, rawStatement := range strings.Split(string(contents), ";") {
			lines := strings.Split(rawStatement, "\n")
			kept := lines[:0]
			for _, line := range lines {
				if !strings.HasPrefix(strings.TrimSpace(line), "--") {
					kept = append(kept, line)
				}
			}
			statement := strings.TrimSpace(strings.Join(kept, "\n"))
			if statement == "" {
				continue
			}
			if _, err := connection.ExecContext(context.Background(), statement); err != nil {
				t.Fatalf("apply migration statement %q: %v", statement, err)
			}
		}
	}

	applyMigration()
	applyMigration()

	var passwordType, primaryColumn string
	if err := connection.QueryRowContext(context.Background(), `
        SELECT COLUMN_TYPE
        FROM information_schema.columns
        WHERE table_schema = DATABASE()
          AND table_name = 't_authors'
          AND column_name = 'author_password'
    `).Scan(&passwordType); err != nil {
		t.Fatal(err)
	}
	if passwordType != "varchar(128)" {
		t.Fatalf("author_password type = %q", passwordType)
	}
	if err := connection.QueryRowContext(context.Background(), `
        SELECT column_name
        FROM information_schema.key_column_usage
        WHERE table_schema = DATABASE()
          AND table_name = 't_post_views'
          AND constraint_name = 'PRIMARY'
    `).Scan(&primaryColumn); err != nil {
		t.Fatal(err)
	}
	if primaryColumn != "post_view_id" {
		t.Fatalf("primary key column = %q", primaryColumn)
	}

	var rowCount, uniqueIndexCount int
	if err := connection.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM t_post_views").Scan(&rowCount); err != nil {
		t.Fatal(err)
	}
	if rowCount != 2 {
		t.Fatalf("migrated row count = %d", rowCount)
	}
	if err := connection.QueryRowContext(context.Background(), `
        SELECT COUNT(*)
        FROM (
            SELECT index_name
            FROM information_schema.statistics
            WHERE table_schema = DATABASE()
              AND table_name = 't_post_views'
              AND non_unique = 0
            GROUP BY index_name
            HAVING GROUP_CONCAT(column_name ORDER BY seq_in_index) = 'post_id,viewed_by'
        ) AS matching_indexes
    `).Scan(&uniqueIndexCount); err != nil {
		t.Fatal(err)
	}
	if uniqueIndexCount != 1 {
		t.Fatalf("post/viewer unique index count = %d", uniqueIndexCount)
	}
}
