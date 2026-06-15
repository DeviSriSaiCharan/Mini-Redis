# MINI REDIS

In Memory Key-Value Store using Go

## Folder Structure
<img src="./assets/folder_structure.png" height="500">

1. /cmd/server/main.go - entry point
2. /internal/store - core logic lives here not importable externally (other projects or modules)


## Phase 1: Simple Key Value Store
Create a simple strut with a map data structure that stores all the key value pairs.
The problem here is when we run two `goroutines` both writing, it creates a `race condition` as both trying to access the shared memory at a time.

```shell
fatal error: concurrent map writes

goroutine 7 [running]:
internal/runtime/maps.fatal({0x100b47519?, 0x100c05ac0?})
	/usr/local/go/src/runtime/panic.go:1181 +0x20
github.com/DeviSriSaiCharan/mini-redis/internal.(*Store).Set(...)
	/Users/charan/Desktop/mini-redis/internal/store.go:14
main.SetValue({0x100b44332?, 0x0?}, {0x100b44336, 0x2}, 0x0?, 0x0?)
	/Users/charan/Desktop/mini-redis/cmd/server/main.go:30 +0x68
created by main.main in goroutine 1
	/Users/charan/Desktop/mini-redis/cmd/server/main.go:16 +0xb8
```

We can fix this `Race Condition` using `locks`.
### Concurrency Primitives
The `sync` package provides various concurrency primitives to manage shared data and synchronize. Some of them are:
1. `sync.Mutex` or `sync.RWMutex`: Mutual exclusion locks to prevent multiple goroutines from accessing the same resource.
2. `sync.WaitGroup`: A mechanism to wait for a collection of goroutines to finish executing.
3. `sync.Cond`: A condition variable that allows goroutines to wait for or broadcast certain events.
4. `sync.Once`: Ensures a function is always executed once (we can use this to implement `Singleton Pattern`).
5. `sync.Map`: A concurrent safe map structure added in Go 1.9, optimized for use cases with high concurrency.
6. `sync/atomic`: Provides low-level atomic memory primitives for advanced scenarios.

We use `sync.Mutex.Lock()` method to acquire lock and `sync.Mutex.Unlock()` to release the lock.

By using this, it ensures that the lock is released when function returns, regardless of whether there’s a panic.
```typescript
defer sync.Mutex.Unlock()
``` 
For read-mostly data structures, `sync.RWMutex` is a better choice than `sync.Mutex`. It allows multiple readers to hold the lock at at a time, as long as there is no writer. When a goroutine acquires the lock for writing, all new and existing readers must wait until the writer is done.
