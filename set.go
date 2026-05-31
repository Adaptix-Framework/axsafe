package axsafe

import "sync"

type Set[K comparable] struct {
	mutex sync.RWMutex
	m     map[K]struct{}
}

func NewSet[K comparable]() Set[K] {
	return Set[K]{
		m: make(map[K]struct{}),
	}
}

func (s *Set[K]) Add(key K) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.m[key] = struct{}{}
}

func (s *Set[K]) Contains(key K) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	_, ok := s.m[key]
	return ok
}

func (s *Set[K]) Len() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return len(s.m)
}

func (s *Set[K]) Drain() []K {
	s.mutex.Lock()
	old := s.m
	s.m = make(map[K]struct{})
	s.mutex.Unlock()

	if len(old) == 0 {
		return nil
	}
	out := make([]K, 0, len(old))
	for k := range old {
		out = append(out, k)
	}
	return out
}

func (s *Set[K]) ForEach(f func(key K) bool) {
	s.mutex.RLock()
	copySet := make([]K, 0, len(s.m))
	for k := range s.m {
		copySet = append(copySet, k)
	}
	s.mutex.RUnlock()

	for _, k := range copySet {
		if !f(k) {
			break
		}
	}
}

func (s *Set[K]) ForEachFast(f func(key K) bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	for k := range s.m {
		if !f(k) {
			break
		}
	}
}
