package keystore

import (
	"sync"
	"testing"
)

func TestSetAndGet(t *testing.T) {
	mi := &ModuleInstance{}
	mi.Clear()

	mi.Set("key1", "value1")
	if got := mi.Get("key1"); got != "value1" {
		t.Errorf("Get() = %v, want %v", got, "value1")
	}
}

func TestGetNonExistent(t *testing.T) {
	mi := &ModuleInstance{}
	mi.Clear()

	if got := mi.Get("nonexistent"); got != "" {
		t.Errorf("Get() = %v, want empty string", got)
	}
}

func TestDelete(t *testing.T) {
	mi := &ModuleInstance{}
	mi.Clear()

	mi.Set("key1", "value1")
	mi.Delete("key1")
	if got := mi.Get("key1"); got != "" {
		t.Errorf("Get() after Delete() = %v, want empty string", got)
	}
}

func TestClear(t *testing.T) {
	mi := &ModuleInstance{}
	mi.Clear()

	mi.Set("key1", "value1")
	mi.Set("key2", "value2")
	mi.Clear()

	if got := mi.Get("key1"); got != "" {
		t.Errorf("Get(key1) after Clear() = %v, want empty string", got)
	}
	if got := mi.Get("key2"); got != "" {
		t.Errorf("Get(key2) after Clear() = %v, want empty string", got)
	}
}

func TestConcurrentAccess(t *testing.T) {
	mi := &ModuleInstance{}
	mi.Clear()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := "key"
			mi.Set(key, "value")
			_ = mi.Get(key)
		}(i)
	}
	wg.Wait()
}

func TestSharedAcrossInstances(t *testing.T) {
	mi1 := &ModuleInstance{}
	mi1.Clear()
	mi2 := &ModuleInstance{}

	mi1.Set("shared", "data")
	if got := mi2.Get("shared"); got != "data" {
		t.Errorf("mi2.Get() = %v, want %v", got, "data")
	}
}

func TestPop(t *testing.T) {
	mi := &ModuleInstance{}
	mi.Clear()

	mi.Set("key1", "value1")
	if got := mi.Pop("key1"); got != "value1" {
		t.Errorf("Pop() = %v, want %v", got, "value1")
	}
	if got := mi.Get("key1"); got != "" {
		t.Errorf("Get() after Pop() = %v, want empty string", got)
	}
}

func TestPopNonExistent(t *testing.T) {
	mi := &ModuleInstance{}
	mi.Clear()

	if got := mi.Pop("nonexistent"); got != "" {
		t.Errorf("Pop() = %v, want empty string", got)
	}
}
