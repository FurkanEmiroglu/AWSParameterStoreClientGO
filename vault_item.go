package parameterstorego

import (
	"strconv"
	"sync"
	"time"
)

type vault struct {
	mu      sync.RWMutex
	mapping map[string]vaultItem
}

func newVault() vault {
	return vault{
		mu:      sync.RWMutex{},
		mapping: make(map[string]vaultItem),
	}
}

func (v *vault) read(k vaultKey) (vaultItem, bool) {
	v.mu.RLock()
	item, found := v.mapping[k.Key()]
	v.mu.RUnlock()
	if !found {
		return vaultItem{}, false
	}
	return item, true
}

func (v *vault) write(i vaultItem) {
	v.mu.Lock()
	v.mapping[i.Key.Key()] = i
	v.mu.Unlock()
}

func (v *vault) delete(k vaultKey) {
	v.mu.Lock()
	delete(v.mapping, k.Key())
	v.mu.Unlock()
}

type vaultKey struct {
	name       string
	decryption bool
}

func (v vaultKey) Key() string {
	return v.name + ":" + strconv.FormatBool(v.decryption)
}

type vaultItem struct {
	Key       vaultKey
	Value     string
	Timestamp time.Time
}

func (vi vaultItem) IsOutdated(seconds int) bool {
	return time.Since(vi.Timestamp) > time.Duration(seconds)*time.Second
}
