package ch2

type Queue struct {
	elems       []int
	front, rear int
	len         int
}

func NewQueue(capacity int) *Queue {
	return &Queue{
		elems: make([]int, capacity),
		front: 0,
		rear:  -1,
		len:   0,
	}
}

func (q *Queue) Enqueue(value int) bool {
	if q.len == len(q.elems) {
		return false
	}
	q.rear = (q.rear + 1) % len(q.elems)
	q.elems[q.rear] = value
	q.len++
	return true
}

func (q *Queue) Deque() (int, bool) {
	if q.len == 0 {
		return 0, false
	}
	data := q.elems[q.front]
	q.front = (q.front + 1) % len(q.elems)
	q.len--
	return data, true
}
