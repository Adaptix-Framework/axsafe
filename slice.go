package axsafe

import (
	"sync"
)

type Slice struct {
	mutex sync.RWMutex
	items []interface{}
}

type SliceItem struct {
	Item interface{}
}

func NewSlice() *Slice {
	return &Slice{}
}

func (sl *Slice) Put(value interface{}) {
	sl.mutex.Lock()
	defer sl.mutex.Unlock()

	sl.items = append(sl.items, value)
}

func (sl *Slice) Get(index uint) (interface{}, bool) {
	sl.mutex.RLock()
	defer sl.mutex.RUnlock()

	if index >= uint(len(sl.items)) {
		return nil, false
	}
	return sl.items[index], true
}

func (sl *Slice) Delete(index uint) {
	sl.mutex.Lock()
	defer sl.mutex.Unlock()

	if index >= uint(len(sl.items)) {
		return
	}
	sl.items = append(sl.items[:index], sl.items[index+1:]...)
}

func (sl *Slice) DirectLock() {
	sl.mutex.RLock()
}

func (sl *Slice) DirectUnlock() {
	sl.mutex.RUnlock()
}

func (sl *Slice) DirectSlice() []interface{} {
	return sl.items
}

func (sl *Slice) CutArray() []interface{} {
	sl.mutex.Lock()
	defer sl.mutex.Unlock()

	array := sl.items
	sl.items = make([]interface{}, 0)
	return array
}

func (sl *Slice) DeleteIf(predicate func(index uint, value interface{}) bool) {
	sl.mutex.Lock()
	defer sl.mutex.Unlock()

	result := sl.items[:0]
	for i, v := range sl.items {
		if !predicate(uint(i), v) {
			result = append(result, v)
		}
	}
	for i := len(result); i < len(sl.items); i++ {
		sl.items[i] = nil
	}
	sl.items = result
}

func (sl *Slice) Len() uint {
	sl.mutex.RLock()
	defer sl.mutex.RUnlock()
	return uint(len(sl.items))
}

func (sl *Slice) Iterator() <-chan SliceItem {

	ch := make(chan SliceItem)

	sl.mutex.RLock()
	copyItems := make([]interface{}, len(sl.items))
	copy(copyItems, sl.items)
	sl.mutex.RUnlock()

	go func() {
		defer close(ch)
		for _, item := range copyItems {
			ch <- SliceItem{Item: item}
		}
	}()
	return ch
}

func (sl *Slice) DirectAccess(callback func(item interface{})) {
	sl.mutex.RLock()
	defer sl.mutex.RUnlock()

	for _, item := range sl.items {
		callback(item)
	}
}
