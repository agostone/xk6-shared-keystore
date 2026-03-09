package keystore

import (
	"sync"

	"go.k6.io/k6/js/modules"
)

func init() {
	modules.Register("k6/x/sharedkeystore", new(RootModule))
}

type RootModule struct{}

type ModuleInstance struct {
	vu modules.VU
}

var (
	store = make(map[string]string)
	mu    sync.RWMutex
)

func (*RootModule) NewModuleInstance(vu modules.VU) modules.Instance {
	return &ModuleInstance{vu: vu}
}

func (mi *ModuleInstance) Exports() modules.Exports {
	return modules.Exports{Default: mi}
}

func (*ModuleInstance) Set(key, value string) {
	mu.Lock()
	store[key] = value
	mu.Unlock()
}

func (*ModuleInstance) Get(key string) string {
	mu.RLock()
	defer mu.RUnlock()
	return store[key]
}

func (*ModuleInstance) Delete(key string) {
	mu.Lock()
	delete(store, key)
	mu.Unlock()
}

func (*ModuleInstance) Pop(key string) string {
	mu.Lock()
	defer mu.Unlock()
	value := store[key]
	delete(store, key)
	return value
}

func (*ModuleInstance) Clear() {
	mu.Lock()
	store = make(map[string]string)
	mu.Unlock()
}
