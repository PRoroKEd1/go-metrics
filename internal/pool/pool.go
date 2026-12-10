package pool

import (
	"reflect"
	"sync"
)

// описывает интерфейс типов, поддерживающих сброс состояния методом Reset.
type Resetter interface {
	Reset()
}

// представляет собой generic-контейнер для переиспользования объектов типа T.
type Pool[T Resetter] struct {
	pool sync.Pool
}

// New создаёт и возвращает указатель на новую структуру Pool.
// Поддерживает как вызов с фабричной функцией New(fn), так и вызов без аргументов New[*MyStruct]().
func New[T Resetter](newFn ...func() T) *Pool[T] {
	return &Pool[T]{
		pool: sync.Pool{
			New: func() any {
				if len(newFn) > 0 && newFn[0] != nil {
					return newFn[0]()
				}
				var zero T
				rt := reflect.TypeOf(zero)
				if rt != nil && rt.Kind() == reflect.Ptr {
					return reflect.New(rt.Elem()).Interface().(T)
				}
				return zero
			},
		},
	}
}

// возвращает объект из пула.
func (p *Pool[T]) Get() T {
	v := p.pool.Get()
	if v == nil {
		var zero T
		return zero
	}
	return v.(T)
}

// сбрасывает состояние объекта методом Reset() и помещает его обратно в пул.
func (p *Pool[T]) Put(x T) {
	x.Reset()
	p.pool.Put(x)
}
