package analytics

import "github.com/Alex-UU-port/goAnalytics/internal/model"

// Ring — кольцевой буфер фиксированного размера для последних N событий.
// Не потокобезопасен: вызывающий код синхронизирует доступ сам.
type Ring struct {
	buf   []model.Event
	size  int
	head  int // индекс, куда будет записан следующий элемент
	count int // сколько элементов уже записано (0..size)
}

// NewRing создаёт буфер на size событий. size должен быть > 0.
func NewRing(size int) *Ring {
	if size <= 0 {
		panic("analytics: ring size must be > 0")
	}
	return &Ring{
		buf:  make([]model.Event, size),
		size: size,
	}
}

// Push добавляет событие, при переполнении затирает самое старое.
func (r *Ring) Push(e model.Event) {
	r.buf[r.head] = e
	r.head = (r.head + 1) % r.size
	if r.count < r.size {
		r.count++
	}
}

// Len возвращает текущее число событий в буфере (0..size).
func (r *Ring) Len() int {
	return r.count
}

// Cap возвращает ёмкость буфера.
func (r *Ring) Cap() int {
	return r.size
}

// Values возвращает копию событий в порядке от старых к новым.
// Копия нужна, чтобы вызывающий код не держал блокировку при обходе.
func (r *Ring) Values() []model.Event {
	out := make([]model.Event, 0, r.count)
	// Старейший элемент: если буфер полон — head (он указывает на самый старый,
	// т.к. следующий Push его затрёт), иначе — 0.
	start := 0
	if r.count == r.size {
		start = r.head
	}
	for i := 0; i < r.count; i++ {
		out = append(out, r.buf[(start+i)%r.size])
	}
	return out
}
