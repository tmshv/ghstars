package store

import (
	"database/sql"
	"errors"
	"testing"
)

func TestSetAndGet(t *testing.T) {
	s, err := NewStorage[string](":memory:")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("key", "value"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	var got string
	if err := s.Get("key", &got); err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got != "value" {
		t.Errorf("expected %q, got %q", "value", got)
	}
}

func TestUpsert(t *testing.T) {
	s, err := NewStorage[string](":memory:")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("key", "first"); err != nil {
		t.Fatalf("first Set failed: %v", err)
	}
	if err := s.Set("key", "second"); err != nil {
		t.Fatalf("second Set failed: %v", err)
	}
	var got string
	if err := s.Get("key", &got); err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got != "second" {
		t.Errorf("expected %q after upsert, got %q", "second", got)
	}
}

func TestGetMissing(t *testing.T) {
	s, err := NewStorage[string](":memory:")
	if err != nil {
		t.Fatal(err)
	}
	var got string
	err = s.Get("nonexistent", &got)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
	if got != "" {
		t.Errorf("expected zero value after missing key, got %q", got)
	}
}

type testItem struct {
	Name  string
	Count int
}

func TestSetComplexType(t *testing.T) {
	s, err := NewStorage[testItem](":memory:")
	if err != nil {
		t.Fatal(err)
	}
	want := testItem{Name: "foo", Count: 42}
	if err := s.Set("item", want); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	var got testItem
	if err := s.Get("item", &got); err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got != want {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}
