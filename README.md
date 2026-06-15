# MINI REDIS

In Memory Key-Value Store using Go

## Folder Structure
<img src="./assets/folder_structure.png" height="500">

1. /cmd/server/main.go - entry point
2. /internal/store - core logic lives here not importable externally (other projects or modules)


## Phase 1: Simple Key Value Store
Create a simple strut with a map data structure that stores all the key value pairs.
The problem here is when we run two `goroutines` both writing, it creates a race condition as both trying to access the shared memory at a time.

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