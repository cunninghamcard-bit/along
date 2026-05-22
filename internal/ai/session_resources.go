package ai

import "sync"

type SessionResourceCleanup func(sessionID string)

var sessionResourceCleanups = struct {
	sync.RWMutex
	items map[int]SessionResourceCleanup
	next  int
}{items: make(map[int]SessionResourceCleanup)}

func RegisterSessionResourceCleanup(cleanup SessionResourceCleanup) func() {
	sessionResourceCleanups.Lock()
	defer sessionResourceCleanups.Unlock()
	id := sessionResourceCleanups.next
	sessionResourceCleanups.next++
	sessionResourceCleanups.items[id] = cleanup
	return func() {
		sessionResourceCleanups.Lock()
		defer sessionResourceCleanups.Unlock()
		delete(sessionResourceCleanups.items, id)
	}
}

func CleanupSessionResources(sessionID string) {
	sessionResourceCleanups.RLock()
	defer sessionResourceCleanups.RUnlock()
	for _, cleanup := range sessionResourceCleanups.items {
		cleanup(sessionID)
	}
}
