package cache

import (
	"time"

	"github.com/beego/beego/v2/server/web"
)

var (
	cache Cache
)

func CacheInst() Cache {
	return cache
}

type Cache interface {
	Set(k string, v interface{}, ex time.Duration) error
	Get(k string, def interface{}) interface{}
}

func init() {
	cacheengine := web.AppConfig.DefaultString("cacheengine", "")
	cachehost := web.AppConfig.DefaultString("cachehost", "")
	cacheport := web.AppConfig.DefaultString("cacheport", "")
	cachedb := web.AppConfig.DefaultInt64("cachedb", 0)

	switch cacheengine {
	case "redis":
		cache = NewRedisCache(cachehost, cacheport, cachedb)
	}
}
