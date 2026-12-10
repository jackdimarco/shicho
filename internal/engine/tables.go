package engine

type neighborList struct {
	pts   [4]Point
	count uint8
}

var (
	neighbors5  [MaxPoints]neighborList
	neighbors7  [MaxPoints]neighborList
	neighbors9  [MaxPoints]neighborList
	neighbors13 [MaxPoints]neighborList

	zobristStone [3][MaxPoints]uint64
	zobristKo    [MaxPoints]uint64
	zobristTurn  uint64
)

func init() {
	initNeighbors(&neighbors5, 5)
	initNeighbors(&neighbors7, 7)
	initNeighbors(&neighbors9, 9)
	initNeighbors(&neighbors13, 13)
	initZobrist()
}

func initNeighbors(table *[MaxPoints]neighborList, size int) {
	for r := range size {
		for c := range size {
			p := Point(r*size + c)
			var nl neighborList
			if r > 0 {
				nl.pts[nl.count] = Point((r-1)*size + c)
				nl.count++
			}
			if r+1 < size {
				nl.pts[nl.count] = Point((r+1)*size + c)
				nl.count++
			}
			if c > 0 {
				nl.pts[nl.count] = Point(r*size + (c - 1))
				nl.count++
			}
			if c+1 < size {
				nl.pts[nl.count] = Point(r*size + (c + 1))
				nl.count++
			}
			table[p] = nl
		}
	}
}

func neighborsFor(size uint8) *[MaxPoints]neighborList {
	switch size {
	case 5:
		return &neighbors5
	case 7:
		return &neighbors7
	case 9:
		return &neighbors9
	case 13:
		return &neighbors13
	default:
		panic("unsupported board size")
	}
}

func splitMix64(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	z := *state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func initZobrist() {
	var seed uint64 = 0x53484943484f3031
	for s := Black; s <= White; s++ {
		for p := range MaxPoints {
			zobristStone[s][p] = splitMix64(&seed)
		}
	}
	for p := range MaxPoints {
		zobristKo[p] = splitMix64(&seed)
	}
	zobristTurn = splitMix64(&seed)
}
