package main

import "fmt"

type Deque struct {
    items []int
}

func NewDeque() *Deque {
    return &Deque{
        items: make([]int, 0),
    }
}

func (d *Deque) PushFront(value int) {
    d.items = append([]int{value}, d.items...)
}

func (d *Deque) PushBack(value int) {
    d.items = append(d.items, value)
}

func (d *Deque) PopFront() (int, bool) {
    if d.IsEmpty() {
        return 0, false
    }
    value := d.items[0]
    d.items = d.items[1:]
    return value, true
}

func (d *Deque) PopBack() (int, bool) {
    if d.IsEmpty() {
        return 0, false
    }
    lastIndex := len(d.items) - 1
    value := d.items[lastIndex]
    d.items = d.items[:lastIndex]
    return value, true
}

func (d *Deque) IsEmpty() bool {
    return len(d.items) == 0
}

func (d *Deque) Size() int {
    return len(d.items)
}

func (d *Deque) Clear() {
    d.items = make([]int, 0)
}

func (d *Deque) Front() (int, bool) {
    if d.IsEmpty() {
        return 0, false
    }
    return d.items[0], true
}

func (d *Deque) Back() (int, bool) {
    if d.IsEmpty() {
        return 0, false
    }
    return d.items[len(d.items)-1], true
}

func (d *Deque) String() string {
    return fmt.Sprintf("%v", d.items)
}
