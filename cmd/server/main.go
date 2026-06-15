package main

import (
	"fmt"
	"sync"

	store "github.com/DeviSriSaiCharan/mini-redis/internal"
)

func main() {
	store := store.CreateStore()

	var wg sync.WaitGroup

	wg.Add(1)
	go SetValue("k1", "v1", &wg, store)
	wg.Add(1)
	go SetValue("k1", "v2", &wg, store)

	wg.Wait()

	val, _ := store.Get("k1")

	fmt.Println("Val: ", val)
}

func SetValue(key, val string, wg *sync.WaitGroup, store *store.Store) {
	defer wg.Done()

	store.Set(key, val)
}
