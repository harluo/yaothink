package rate

import "time"

// 汇率缓存条目。
type CacheEntry struct {
	Value   float64
	Expires time.Time
}
