package set

import "testing"

func TestNewSet(t *testing.T) {
	s := New[int]()
	if s == nil {
		t.Errorf("New[int]() should not return nil")
	}
	if len(s.Items()) != 0 {
		t.Errorf("New[int]() should create an empty set")
	}
}

func TestAdd(t *testing.T) {
	s := New[int]()
	s.Add(1)
	if !s.Has(1) {
		t.Errorf("Add(1) should add 1 to the set")
	}
}

func TestDel(t *testing.T) {
	s := New[int]()
	s.Add(1)
	s.Del(1)
	if s.Has(1) {
		t.Errorf("Del(1) should remove 1 from the set")
	}
}

func TestHas(t *testing.T) {
	s := New[int]()
	s.Add(1)
	if !s.Has(1) {
		t.Errorf("Has(1) should return true after 1 has been added")
	}
	if s.Has(2) {
		t.Errorf("Has(2) should return false when 2 has not been added")
	}
}

func TestItems(t *testing.T) {
	s := New[int]()
	s.Add(1)
	s.Add(2)
	items := s.Items()
	expectedCount := 2
	if len(items) != expectedCount {
		t.Errorf("Items() should return a slice of length %v, got %v", expectedCount, len(items))
	}
	contains := make(map[int]bool)
	for _, item := range items {
		contains[item] = true
	}
	for i := 1; i <= expectedCount; i++ {
		if !contains[i] {
			t.Errorf("Items() should contain %v", i)
		}
	}
}

func TestNewStringSet(t *testing.T) {
	s := New[string]()
	if s == nil {
		t.Errorf("New[string]() should not return nil")
	}
	if len(s.Items()) != 0 {
		t.Errorf("New[string]() should create an empty set")
	}
}

func TestAddString(t *testing.T) {
	s := New[string]()
	s.Add("one")
	if !s.Has("one") {
		t.Errorf("Add(\"one\") should add \"one\" to the set")
	}
}

func TestDelString(t *testing.T) {
	s := New[string]()
	s.Add("one")
	s.Del("one")
	if s.Has("one") {
		t.Errorf("Del(\"one\") should remove \"one\" from the set")
	}
}

func TestHasString(t *testing.T) {
	s := New[string]()
	s.Add("one")
	if !s.Has("one") {
		t.Errorf("Has(\"one\") should return true after \"one\" has been added")
	}
	if s.Has("two") {
		t.Errorf("Has(\"two\") should return false when \"two\" has not been added")
	}
}

func TestItemsString(t *testing.T) {
	s := New[string]()
	s.Add("one")
	s.Add("two")
	items := s.Items()
	expectedCount := 2
	if len(items) != expectedCount {
		t.Errorf("Items() should return a slice of length %v, got %v", expectedCount, len(items))
	}
	contains := make(map[string]bool)
	for _, item := range items {
		contains[item] = true
	}
	if !contains["one"] || !contains["two"] {
		t.Errorf("Items() should contain \"one\" and \"two\"")
	}
}
