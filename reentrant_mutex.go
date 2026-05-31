package axsafe

import (
	"bytes"
	"runtime"
	"strconv"
	"sync/atomic"
)

type ReentrantMutex struct {
	sem   chan struct{}
	owner atomic.Int64 // goid of current owner, 0 when unlocked
	depth int          // re-entry depth; only mutated by the owner
}

func NewReentrantMutex() *ReentrantMutex {
	return &ReentrantMutex{sem: make(chan struct{}, 1)}
}

func (m *ReentrantMutex) Lock() {
	gid := getGoid()
	if m.owner.Load() == gid {
		m.depth++
		return
	}
	m.sem <- struct{}{}
	m.owner.Store(gid)
	m.depth = 1
}

func (m *ReentrantMutex) Unlock() {
	if m.owner.Load() != getGoid() {
		panic("axsafe.ReentrantMutex: Unlock from non-owner goroutine")
	}
	m.depth--
	if m.depth == 0 {
		m.owner.Store(0)
		<-m.sem
	}
}

func getGoid() int64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	s := buf[:n]
	s = bytes.TrimPrefix(s, []byte("goroutine "))
	i := bytes.IndexByte(s, ' ')
	if i < 0 {
		return 0
	}
	id, err := strconv.ParseInt(string(s[:i]), 10, 64)
	if err != nil {
		return 0
	}
	return id
}
