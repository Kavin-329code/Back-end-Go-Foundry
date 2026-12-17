# Chapter 14: Mutexes (`sync.Mutex` vs `sync.RWMutex`)

## 1. Why Do We Need Mutexes?
A **mutex** (*mutual exclusion* lock) protects shared memory when multiple goroutines run concurrently.
Without a mutex:
1. **Lost Updates (Data Races):** Two goroutines read the same counter value before either writes back, causing increments to vanish.
2. **Map Panics:** Go maps are not thread-safe. Reading and writing a map concurrently crashes the program (`fatal error: concurrent map read and map write`).

## 2. `sync.Mutex` vs `sync.RWMutex` Side-by-Side

| Feature | `sync.Mutex` (`l01_mutex`) | `sync.RWMutex` (`l04_rw_mutex`) |
| :--- | :--- | :--- |
| **Lock Methods** | `Lock()` / `Unlock()` | `Lock()` / `Unlock()` + `RLock()` / `RUnlock()` |
| **Concurrent Readers** | **1 at a time** (readers block each other) | **Unlimited** (readers overlap safely) |
| **Writers** | **1 at a time** (blocks everyone) | **1 at a time** (blocks all readers & writers) |
| **Best Used When** | Reads and writes happen equally often | **Read-heavy** workloads (caches, counters, lookups) |

## 3. Why `mu` Is a Pointer (`*sync.Mutex` / `*sync.RWMutex`)
In both lessons, methods use a value receiver (`func (sc safeCounter) ...`), which copies the `safeCounter` struct on every call. Storing `mu` as a **pointer** ensures every copy locks and unlocks the **exact same mutex instance** in memory. (A Go `map` is already a reference header under the hood, so copies also share the same underlying map.)

## 4. Golden Rules
* **Always `defer` your unlock** (`defer sc.mu.Unlock()` or `defer sc.mu.RUnlock()`) immediately after acquiring the lock so panics or early returns never leave a lock stuck forever (deadlock).
* **Never write inside `RLock()`:** `RLock()` allows multiple goroutines inside at once—mutating data inside `RLock()` causes a data race or map crash.
