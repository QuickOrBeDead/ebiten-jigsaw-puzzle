package common

// Signal broadcasts typed state changes to connected slot callbacks.
type Signal[T any] struct {
	slots []func(T)
}

func (s *Signal[T]) Connect(fn func(T)) {
	s.slots = append(s.slots, fn)
}

func (s *Signal[T]) Emit(v T) {
	for _, fn := range s.slots {
		fn(v)
	}
}
