package store

const ChunkLimit = 64

type List struct {
	Curr *Chunk
	Len  int
}

type Chunk struct {
	Left  *Chunk
	Right *Chunk
	Data  [][]byte
}

func NewList() *List {
	return &List{Curr: NewChunk()}
}

func NewChunk() *Chunk {
	d := make([][]byte, 0, ChunkLimit)
	return &Chunk{
		Left:  nil,
		Right: nil,
		Data:  d,
	}
}

func (l *List) RPush(val []byte) {
	if len(l.Curr.Data) >= ChunkLimit {
		nc := NewChunk()
		l.Curr.Right = nc
		nc.Left = l.Curr
		l.Curr = nc
	}

	l.Curr.Data = append(l.Curr.Data, val)
	l.Len += 1
}
