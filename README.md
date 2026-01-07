# In-Memory Cache

Простой пакет для кэширования данных в памяти на Go.

## Установка

```bash
go get github.com/yourusername/golang/in_memory_cache
```

## Использование

```go
package main

import (
	"fmt"
	"golang/in_memory_cache"
)

func main() {
	// Сохранить значение
	in_memory_cache.Set("key", "value")
	
	// Получить значение
	item := in_memory_cache.Get("key")
	if item != nil {
		fmt.Println(item.Value) // output: value
	}
	
	// Удалить значение
	in_memory_cache.Delete("key")
}
```

## API

### `Set(key string, value interface{}) bool`
Сохраняет значение в кэш.

### `Get(key string) *CacheItem`
Получает значение из кэша. Возвращает `nil` если ключ не найден.

### `Delete(key string) bool`
Удаляет значение из кэша.

## Лицензия

MIT
