package models

import (
	"errors"
	"reflect"
	"testing"

	"github.com/yunge/sphinx"
)

func TestSearchModel(t *testing.T) {
	t.Parallel()

	queryError := errors.New("query failed")
	client := &stubSearchClient{err: queryError}
	model := &SearchModel{
		newClient: func() searchClient { return client },
		posts:     &stubPostFinder{},
	}
	if _, err := model.Search("term"); !errors.Is(err, queryError) {
		t.Fatalf("query error = %v", err)
	}
	if !client.closed {
		t.Fatal("search client was not closed after an error")
	}

	client = &stubSearchClient{result: &sphinx.Result{}}
	model.newClient = func() searchClient { return client }
	if _, err := model.Search("term"); err == nil || err.Error() != "no search results." {
		t.Fatalf("empty result error = %v", err)
	}

	loadError := errors.New("load posts")
	client = weightedSearchClient()
	postFinder := &stubPostFinder{posts: []*Post{{PostId: 1}}, err: loadError}
	model.newClient = func() searchClient { return client }
	model.posts = postFinder
	if posts, err := model.Search("term"); !errors.Is(err, loadError) || len(posts) != 1 {
		t.Fatalf("post load result = %#v, %v", posts, err)
	}

	client = weightedSearchClient()
	postFinder = &stubPostFinder{posts: []*Post{{PostId: 1}, {PostId: 2}, {PostId: 3}}}
	model.newClient = func() searchClient { return client }
	model.posts = postFinder
	posts, err := model.Search("term")
	if err != nil {
		t.Fatal(err)
	}
	ids := []int{posts[0].PostId, posts[1].PostId, posts[2].PostId}
	if want := []int{2, 3, 1}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("sorted IDs = %v, want %v", ids, want)
	}
	if want := []int{1, 2, 3}; !reflect.DeepEqual(postFinder.ids, want) {
		t.Fatalf("loaded IDs = %v, want %v", postFinder.ids, want)
	}
	if want := []interface{}{false, true, true}; !reflect.DeepEqual(postFinder.args, want) {
		t.Fatalf("post loader args = %#v, want %#v", postFinder.args, want)
	}
}

type stubSearchClient struct {
	result *sphinx.Result
	err    error
	closed bool
}

func (s *stubSearchClient) Query(_, _, _ string) (*sphinx.Result, error) {
	return s.result, s.err
}

func (s *stubSearchClient) Close() error {
	s.closed = true
	return nil
}

type stubPostFinder struct {
	posts []*Post
	err   error
	ids   []int
	args  []interface{}
}

func (s *stubPostFinder) IdIn(ids []int, args ...interface{}) ([]*Post, error) {
	s.ids = append([]int(nil), ids...)
	s.args = append([]interface{}(nil), args...)
	return s.posts, s.err
}

func weightedSearchClient() *stubSearchClient {
	return &stubSearchClient{result: &sphinx.Result{Matches: []sphinx.Match{
		{DocId: 1, Weight: 10},
		{DocId: 2, Weight: 30},
		{DocId: 3, Weight: 30},
	}}}
}
