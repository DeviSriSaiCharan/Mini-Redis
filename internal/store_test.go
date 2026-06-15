package store

import (
	"testing"
	"time"
)

func TestSet(t *testing.T) {
	store := &Store{
		Data: make(map[string]string),
	}

	go store.Set("k1", "v1")
	go store.Set("k1", "v2")

	time.Sleep(time.Second)
}
