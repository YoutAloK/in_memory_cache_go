package in_memory_cache

type CacheItem struct {
	Key   string
	Value interface{}
}

var storage = make(map[string]interface{})

func NewCache() *CacheItem {
	return &CacheItem{}
}

func Set(key string, value interface{}) bool {
	storage[key] = value
	return true
}

func Get(key string) *CacheItem {
	value, exists := storage[key]
	if !exists {
		return nil
	}
	return &CacheItem{
		Key:   key,
		Value: value,
	}
}

func Delete(key string) bool {
	delete(storage, key)
	return true
}
