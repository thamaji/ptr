package ptr

import (
	"iter"
)

// 値からポインタをつくる。
func From[V any](v V) *V {
	return &v
}

// イテレータをつくる。
func Iter[V any](p *V) iter.Seq[V] {
	return func(yield func(V) bool) {
		if p == nil {
			return
		}

		_ = yield(*p)
	}
}

// 値を返す。
func Get[V any](p *V) (V, bool) {
	if p == nil {
		return *new(V), false
	}

	return *p, true
}

// 値を返す。無い場合は defaultValue を返す。
func GetOrElse[V any](p *V, defaultValue V) V {
	if p == nil {
		return defaultValue
	}

	return *p
}

// 値を返す。無い場合は関数の実行結果を返す。
func GetOrFunc[V any](p *V, f func() (V, error)) (V, error) {
	if p == nil {
		return f()
	}

	return *p, nil
}
