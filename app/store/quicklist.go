package store

const ChunkLimit = 64

type List struct {
	Left  *Chunk
	Right *Chunk
	Count int
}

type Chunk struct {
	Prev *Chunk
	Next *Chunk
	Data [][]byte
}

func NewChunk() *Chunk {
	d := make([][]byte, 0, ChunkLimit)
	return &Chunk{
		Prev: nil,
		Next: nil,
		Data: d,
	}
}

func NewList() *List {
	c := NewChunk()
	return &List{Left: c, Right: c}
}

func (l *List) RPush(val []byte) {
	if len(l.Right.Data) >= ChunkLimit {
		nc := NewChunk()
		l.Right.Next = nc
		nc.Prev = l.Right
		l.Right = nc
	}

	l.Right.Data = append(l.Right.Data, val)
	l.Count += 1
}

func (l *List) LPush(val []byte) {
	if len(l.Left.Data) >= ChunkLimit {
		nc := NewChunk()
		l.Left.Prev = nc
		nc.Next = l.Left
		l.Left = nc
	}

	l.Left.Data = append([][]byte{val}, l.Left.Data...)
	l.Count += 1
}

func (l *List) LRange(start, stop int) [][]byte {
	if start < 0 {
		start += l.Count
	}
	if stop < 0 {
		stop += l.Count
	}

	start = max(0, start)
	stop = min(stop, l.Count-1)

	if start > stop {
		return [][]byte{}
	}

	cur := l.Left
	offset := start
	for offset >= len(cur.Data) {
		offset -= len(cur.Data)
		cur = cur.Next
	}

	need := stop - start + 1
	buf := make([][]byte, 0, need)

	for len(cur.Data)-offset < need {
		buf = append(buf, cur.Data[offset:]...)
		need -= len(cur.Data[offset:])
		cur = cur.Next
		offset = 0
	}

	if need > 0 {
		buf = append(buf, cur.Data[offset:need+offset]...)
	}

	return buf
}

func (l *List) LPop() []byte {
	if l.Count == 0 {
		return nil
	}

	l.Count -= 1
	b := l.Left.Data[0]

	if len(l.Left.Data) > 1 {
		l.Left.Data = l.Left.Data[1:]
		return b
	}

	if l.Left.Next != nil {
		t := l.Left.Next
		t.Prev = nil
		l.Left = t
	}

	return b
}
