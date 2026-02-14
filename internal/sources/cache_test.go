// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sources

import (
	"testing"
	"time"
)

func TestCacheSetGet(t *testing.T) {
	c := &Cache{
		items: make(map[string]Item),
	}

	c.Set("key1", "value1")
	val, found := c.Get("key1")
	if !found {
		t.Fatal("expected to find key1")
	}
	if val != "value1" {
		t.Errorf("expected value1, got %v", val)
	}

	_, found = c.Get("nonexistent")
	if found {
		t.Error("expected not to find nonexistent key")
	}
}

func TestCacheDelete(t *testing.T) {
	c := &Cache{
		items: make(map[string]Item),
	}

	c.Set("key1", "value1")
	c.Delete("key1")
	_, found := c.Get("key1")
	if found {
		t.Fatal("expected key1 to be deleted")
	}

	// Deleting nonexistent key should not panic
	c.Delete("nonexistent")
}

func TestCacheOnEvict(t *testing.T) {
	evictedKey := ""
	evictedVal := any(nil)
	onEvict := func(key string, val any) {
		evictedKey = key
		evictedVal = val
	}

	c := &Cache{
		items:   make(map[string]Item),
		onEvict: onEvict,
	}

	c.Set("key1", "value1")
	c.Set("key1", "value2") // Should trigger eviction of value1

	if evictedKey != "key1" {
		t.Errorf("expected evicted key key1, got %s", evictedKey)
	}
	if evictedVal != "value1" {
		t.Errorf("expected evicted value value1, got %v", evictedVal)
	}

	evictedKey = ""
	evictedVal = nil
	c.Delete("key1")
	if evictedKey != "key1" {
		t.Errorf("expected evicted key key1, got %s", evictedKey)
	}
	if evictedVal != "value2" {
		t.Errorf("expected evicted value value2, got %v", evictedVal)
	}
}

func TestCacheExpiration(t *testing.T) {
	c := &Cache{
		items: make(map[string]Item),
	}

	now := time.Now().UnixNano()
	c.items["expired"] = Item{Value: "val1", ExpiresAt: now - 100}
	c.items["notExpired"] = Item{Value: "val2", ExpiresAt: now + int64(time.Hour)}

	_, found := c.Get("expired")
	if found {
		t.Error("expected Get on expired item to return found=false")
	}

	val, found := c.Get("notExpired")
	if !found {
		t.Error("expected Get on non-expired item to return found=true")
	}
	if val != "val2" {
		t.Errorf("expected val2, got %v", val)
	}
}

func TestCacheDeleteExpired(t *testing.T) {
	evictedKeys := make(map[string]bool)
	onEvict := func(key string, val any) {
		evictedKeys[key] = true
	}

	c := &Cache{
		items:   make(map[string]Item),
		onEvict: onEvict,
	}

	now := time.Now().UnixNano()
	c.items["expired"] = Item{Value: "val1", ExpiresAt: now - 100}
	c.items["notExpired"] = Item{Value: "val2", ExpiresAt: now + int64(time.Hour)}

	c.DeleteExpired()

	if _, found := c.items["expired"]; found {
		t.Error("expected 'expired' to be deleted")
	}
	if _, found := evictedKeys["expired"]; !found {
		t.Error("expected 'expired' to be evicted via callback")
	}
	if _, found := c.items["notExpired"]; !found {
		t.Error("expected 'notExpired' to remain")
	}
}

func TestNewCache(t *testing.T) {
	c := NewCache(nil)
	if c == nil {
		t.Fatal("NewCache returned nil")
	}
	if c.items == nil {
		t.Error("NewCache didn't initialize items map")
	}
}
