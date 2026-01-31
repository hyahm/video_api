package cache

import "sync"

// 本地数据库缓存

var Perms *Role

func init() {
	Perms = &Role{
		roles: make(map[Page]string),
		mu:    sync.RWMutex{},
	}
}

type Role struct {
	roles map[Page]string
	mu    sync.RWMutex
}

func (r *Role) Set(key Page, value string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.roles[key] = value
}

// 通过roles id 获取roles name
func (r *Role) GetNames(roles []int64) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(roles))
	for _, v := range roles {
		if _, ok := r.roles[Page(v)]; ok {
			names = append(names, r.roles[Page(v)])
		}
	}
	return names
}
