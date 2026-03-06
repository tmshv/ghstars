package main

import (
	"errors"
	"testing"
	"time"

	"github.com/tmshv/ghstars/github"
)

func TestMonthsPassed(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name     string
		t        time.Time
		expected int
	}{
		{"zero days", now, 0},
		{"45 days", now.Add(-45 * 24 * time.Hour), 1},
		{"365 days", now.Add(-365 * 24 * time.Hour), 12},
		{"two years", now.Add(-730 * 24 * time.Hour), 24},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := monthsPassed(tt.t)
			if got != tt.expected {
				t.Errorf("monthsPassed(%v) = %d, want %d", tt.t, got, tt.expected)
			}
		})
	}
}

func TestGetItems_filterArchived(t *testing.T) {
	m := model{
		items: []repoitem{
			{url: "https://github.com/user/active", archived: false},
			{url: "https://github.com/user/old", archived: true},
		},
		showArchived: false,
	}
	got := m.getItems()
	if len(got) != 1 {
		t.Fatalf("expected 1 item, got %d", len(got))
	}
	if got[0].(repoitem).url != "https://github.com/user/active" {
		t.Errorf("unexpected item URL: %s", got[0].(repoitem).url)
	}
}

func TestGetItems_showArchived(t *testing.T) {
	m := model{
		items: []repoitem{
			{url: "https://github.com/user/active", archived: false},
			{url: "https://github.com/user/old", archived: true},
		},
		showArchived: true,
	}
	got := m.getItems()
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d", len(got))
	}
}

func TestUpdate_AddStarMsg(t *testing.T) {
	m := initialModel("testuser", nil, false)
	star := &github.GhStarV3{}
	star.Repo.HTMLURL = "https://github.com/user/repo"
	star.Repo.Language = "Go"
	star.Repo.Description = "test repo"
	star.StarredAt = time.Now()
	star.Repo.UpdatedAt = time.Now()

	newModel, _ := m.Update(AddStarMsg{star: star})
	got := newModel.(model)

	if len(got.items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(got.items))
	}
	if got.items[0].url != "https://github.com/user/repo" {
		t.Errorf("unexpected URL: %s", got.items[0].url)
	}
	if got.items[0].lang != "Go" {
		t.Errorf("unexpected lang: %s", got.items[0].lang)
	}
}

func TestUpdate_errMsg(t *testing.T) {
	m := initialModel("testuser", nil, false)
	testErr := errors.New("test error")

	newModel, _ := m.Update(errMsg(testErr))
	got := newModel.(model)

	if got.err == nil {
		t.Fatal("expected error to be set on model")
	}
	if got.err.Error() != "test error" {
		t.Errorf("unexpected error: %v", got.err)
	}
}
