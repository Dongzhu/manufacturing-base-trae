package cache

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

type TestData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestNew_NoRedis(t *testing.T) {
	c := New("", "")
	if c == nil {
		t.Fatal("New returned nil")
	}
	if c.enabled {
		t.Error("New with empty addr should have enabled=false")
	}
	if c.redis != nil {
		t.Error("New with empty addr should have redis=nil")
	}
}

func TestGetJSON_MemoryOnly_CacheMiss(t *testing.T) {
	c := New("", "")
	var dest TestData

	loadCount := 0
	err := c.GetJSON(context.Background(), "test-key", &dest, TTLList, func() ([]byte, error) {
		loadCount++
		return json.Marshal(TestData{ID: "1", Name: "Test"})
	})

	if err != nil {
		t.Fatalf("GetJSON error: %v", err)
	}
	if loadCount != 1 {
		t.Errorf("GetJSON loadCount=%d, want 1", loadCount)
	}
	if dest.ID != "1" || dest.Name != "Test" {
		t.Errorf("GetJSON dest=%+v, want TestData{ID:1, Name:Test}", dest)
	}
}

func TestGetJSON_MemoryOnly_CacheHit(t *testing.T) {
	c := New("", "")
	var dest1, dest2 TestData

	loadCount := 0
	err := c.GetJSON(context.Background(), "test-key", &dest1, TTLList, func() ([]byte, error) {
		loadCount++
		return json.Marshal(TestData{ID: "1", Name: "Test"})
	})
	if err != nil {
		t.Fatalf("GetJSON first call error: %v", err)
	}

	err = c.GetJSON(context.Background(), "test-key", &dest2, TTLList, func() ([]byte, error) {
		loadCount++
		return json.Marshal(TestData{ID: "2", Name: "Test2"})
	})
	if err != nil {
		t.Fatalf("GetJSON second call error: %v", err)
	}

	if loadCount != 1 {
		t.Errorf("GetJSON loadCount=%d, want 1 (cache hit)", loadCount)
	}
	if dest2.ID != "1" || dest2.Name != "Test" {
		t.Errorf("GetJSON dest2=%+v, want TestData{ID:1, Name:Test} (cached)", dest2)
	}
}

func TestGetJSON_MemoryOnly_CacheExpiry(t *testing.T) {
	c := New("", "")
	var dest1, dest2 TestData

	loadCount := 0
	err := c.GetJSON(context.Background(), "test-expire", &dest1, TTLList, func() ([]byte, error) {
		loadCount++
		return json.Marshal(TestData{ID: "1", Name: "Test"})
	})
	if err != nil {
		t.Fatalf("GetJSON first call error: %v", err)
	}

	c.InvalidatePrefixes(context.Background(), "test-expire")

	err = c.GetJSON(context.Background(), "test-expire", &dest2, TTLList, func() ([]byte, error) {
		loadCount++
		return json.Marshal(TestData{ID: "2", Name: "Test2"})
	})
	if err != nil {
		t.Fatalf("GetJSON second call error: %v", err)
	}

	if loadCount != 2 {
		t.Errorf("GetJSON loadCount=%d, want 2 (cache invalidated)", loadCount)
	}
	if dest2.ID != "2" || dest2.Name != "Test2" {
		t.Errorf("GetJSON dest2=%+v, want TestData{ID:2, Name:Test2} (reloaded)", dest2)
	}
}

func TestInvalidatePrefixes_MemoryOnly(t *testing.T) {
	c := New("", "")
	var dest1, dest2 TestData

	err := c.GetJSON(context.Background(), "prefix:key1", &dest1, TTLList, func() ([]byte, error) {
		return json.Marshal(TestData{ID: "1", Name: "Test1"})
	})
	if err != nil {
		t.Fatalf("GetJSON first call error: %v", err)
	}

	c.InvalidatePrefixes(context.Background(), "prefix:")

	err = c.GetJSON(context.Background(), "prefix:key1", &dest2, TTLList, func() ([]byte, error) {
		return json.Marshal(TestData{ID: "2", Name: "Test2"})
	})
	if err != nil {
		t.Fatalf("GetJSON second call error: %v", err)
	}

	if dest2.ID != "2" || dest2.Name != "Test2" {
		t.Errorf("GetJSON dest2=%+v, want TestData{ID:2, Name:Test2} (invalidated)", dest2)
	}
}

func TestInvalidatePrefixes_MultipleKeys(t *testing.T) {
	c := New("", "")
	var dest1, dest2, dest3 TestData

	err := c.GetJSON(context.Background(), "prefix:key1", &dest1, TTLList, func() ([]byte, error) {
		return json.Marshal(TestData{ID: "1", Name: "Test1"})
	})
	if err != nil {
		t.Fatalf("GetJSON key1 error: %v", err)
	}

	err = c.GetJSON(context.Background(), "prefix:key2", &dest2, TTLList, func() ([]byte, error) {
		return json.Marshal(TestData{ID: "2", Name: "Test2"})
	})
	if err != nil {
		t.Fatalf("GetJSON key2 error: %v", err)
	}

	err = c.GetJSON(context.Background(), "other:key", &dest3, TTLList, func() ([]byte, error) {
		return json.Marshal(TestData{ID: "3", Name: "Test3"})
	})
	if err != nil {
		t.Fatalf("GetJSON other key error: %v", err)
	}

	c.InvalidatePrefixes(context.Background(), "prefix:")

	var newDest1, newDest2, newDest3 TestData
	loadCount1, loadCount2, loadCount3 := 0, 0, 0

	err = c.GetJSON(context.Background(), "prefix:key1", &newDest1, TTLList, func() ([]byte, error) {
		loadCount1++
		return json.Marshal(TestData{ID: "11", Name: "NewTest1"})
	})
	if err != nil {
		t.Fatalf("GetJSON key1 after invalidate error: %v", err)
	}

	err = c.GetJSON(context.Background(), "prefix:key2", &newDest2, TTLList, func() ([]byte, error) {
		loadCount2++
		return json.Marshal(TestData{ID: "22", Name: "NewTest2"})
	})
	if err != nil {
		t.Fatalf("GetJSON key2 after invalidate error: %v", err)
	}

	err = c.GetJSON(context.Background(), "other:key", &newDest3, TTLList, func() ([]byte, error) {
		loadCount3++
		return json.Marshal(TestData{ID: "33", Name: "NewTest3"})
	})
	if err != nil {
		t.Fatalf("GetJSON other key after invalidate error: %v", err)
	}

	if loadCount1 != 1 {
		t.Errorf("GetJSON key1 loadCount=%d, want 1 (invalidated)", loadCount1)
	}
	if loadCount2 != 1 {
		t.Errorf("GetJSON key2 loadCount=%d, want 1 (invalidated)", loadCount2)
	}
	if loadCount3 != 0 {
		t.Errorf("GetJSON other key loadCount=%d, want 0 (not invalidated)", loadCount3)
	}

	if newDest1.ID != "11" || newDest1.Name != "NewTest1" {
		t.Errorf("GetJSON newDest1=%+v, want TestData{ID:11, Name:NewTest1}", newDest1)
	}
	if newDest2.ID != "22" || newDest2.Name != "NewTest2" {
		t.Errorf("GetJSON newDest2=%+v, want TestData{ID:22, Name:NewTest2}", newDest2)
	}
	if newDest3.ID != "3" || newDest3.Name != "Test3" {
		t.Errorf("GetJSON newDest3=%+v, want TestData{ID:3, Name:Test3} (still cached)", newDest3)
	}
}

func TestStatus_MemoryOnly(t *testing.T) {
	c := New("", "")
	status := c.Status(context.Background())
	if status != "memory_only" {
		t.Errorf("Status()=%q, want %q", status, "memory_only")
	}
}

func TestInvalidateDashboard_NilCache(t *testing.T) {
	InvalidateDashboard(context.Background(), nil)
}

func TestGetJSON_EmptyKey(t *testing.T) {
	c := New("", "")
	var dest TestData

	err := c.GetJSON(context.Background(), "", &dest, TTLList, func() ([]byte, error) {
		return json.Marshal(TestData{ID: "1", Name: "Test"})
	})

	if err != nil {
		t.Fatalf("GetJSON with empty key error: %v", err)
	}
	if dest.ID != "1" {
		t.Errorf("GetJSON dest.ID=%q, want %q", dest.ID, "1")
	}
}

func TestGetJSON_LoaderError(t *testing.T) {
	c := New("", "")
	var dest TestData

	err := c.GetJSON(context.Background(), "error-key", &dest, TTLList, func() ([]byte, error) {
		return nil, ErrLoaderFailed
	})

	if err != ErrLoaderFailed {
		t.Errorf("GetJSON with loader error: got err=%v, want ErrLoaderFailed", err)
	}
}

var ErrLoaderFailed = errors.New("loader failed")