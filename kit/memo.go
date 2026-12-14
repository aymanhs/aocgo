package kit

// Memo returns a memoized recursive function. f receives self, the memoized
// function itself, so it can recurse: Memo(func(self func(int) int, n int) int {...}).
// The key must be comparable (use a struct or array for several arguments).
func Memo[K comparable, V any](f func(self func(K) V, k K) V) func(K) V {
	cache := map[K]V{}
	var self func(K) V
	self = func(k K) V {
		if v, ok := cache[k]; ok {
			return v
		}
		v := f(self, k)
		cache[k] = v
		return v
	}
	return self
}
