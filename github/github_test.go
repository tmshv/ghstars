package github

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"
)

func TestUnmarshalStars(t *testing.T) {
	raw := `[{"starred_at":"2023-01-15T10:00:00Z","repo":{"id":1,"name":"foo","full_name":"user/foo","html_url":"https://github.com/user/foo","description":"A repo","language":"Go","stargazers_count":42,"topics":["go","cli"],"archived":false,"updated_at":"2023-06-01T00:00:00Z"}}]`
	var stars []GhStarV3
	err := json.Unmarshal([]byte(raw), &stars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stars) != 1 {
		t.Fatalf("expected 1 star, got %d", len(stars))
	}
	s := stars[0]
	if s.Repo.Name != "foo" {
		t.Errorf("expected name 'foo', got %q", s.Repo.Name)
	}
	if s.Repo.Language != "Go" {
		t.Errorf("expected language 'Go', got %q", s.Repo.Language)
	}
	if s.Repo.StargazersCount != 42 {
		t.Errorf("expected 42 stars, got %d", s.Repo.StargazersCount)
	}
	expectedTime := time.Date(2023, 1, 15, 10, 0, 0, 0, time.UTC)
	if !s.StarredAt.Equal(expectedTime) {
		t.Errorf("StarredAt = %v, want %v", s.StarredAt, expectedTime)
	}
	if len(s.Repo.Topics) != 2 {
		t.Errorf("expected 2 topics, got %d: %v", len(s.Repo.Topics), s.Repo.Topics)
	}
	if s.Repo.Topics[0] != "go" || s.Repo.Topics[1] != "cli" {
		t.Errorf("unexpected topics: %v", s.Repo.Topics)
	}
}

func TestUnmarshalEmpty(t *testing.T) {
	var stars []GhStarV3
	err := json.Unmarshal([]byte(`[]`), &stars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stars) != 0 {
		t.Errorf("expected 0 stars, got %d", len(stars))
	}
}

func TestUnmarshalError(t *testing.T) {
	var stars []GhStarV3
	err := json.Unmarshal([]byte(`not json`), &stars)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

func TestResultUnwrap(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		star := GhStarV3{StarredAt: time.Date(2023, 1, 15, 10, 0, 0, 0, time.UTC)}
		r := result{val: star}
		got, err := r.Unwrap()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("expected non-nil *GhStarV3")
		}
		if !got.StarredAt.Equal(star.StarredAt) {
			t.Errorf("StarredAt = %v, want %v", got.StarredAt, star.StarredAt)
		}
	})
	t.Run("error path", func(t *testing.T) {
		r := result{err: errors.New("something went wrong")}
		_, err := r.Unwrap()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if err.Error() != "something went wrong" {
			t.Errorf("err = %q, want %q", err.Error(), "something went wrong")
		}
	})
}

func TestGetCachedStars(t *testing.T) {
	t.Run("returns file contents", func(t *testing.T) {
		f, err := os.CreateTemp("", "gh_cache_*.json")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(f.Name())
		want := []byte(`[{"starred_at":"2023-01-15T10:00:00Z","repo":{}}]`)
		if _, err := f.Write(want); err != nil {
			t.Fatal(err)
		}
		f.Close()

		gh := &Github{}
		got, err := gh.getCachedStars(f.Name())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(got) != string(want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("missing file returns error", func(t *testing.T) {
		gh := &Github{}
		_, err := gh.getCachedStars("/nonexistent/path/file.json")
		if err == nil {
			t.Fatal("expected error for missing file, got nil")
		}
	})
}
