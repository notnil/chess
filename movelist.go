package chess

// allocateMoves keeps a fresh public move list in a single allocation.
// The pointer array comes first so the garbage collector can skip scanning
// the moves. Capacities follow common Go allocation sizes on 64-bit systems.
// The caller trims both slices to the number of legal moves.
func allocateMoves(n int) ([]Move, []*Move) {
	if n > 26 {
		return allocateManyMoves(n)
	}
	if n <= 16 {
		return allocateFewMoves(n)
	}
	switch {
	case n <= 17:
		var b struct {
			refs  [17]*Move
			moves [17]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 20:
		var b struct {
			refs  [20]*Move
			moves [20]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 21:
		var b struct {
			refs  [21]*Move
			moves [21]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 23:
		var b struct {
			refs  [23]*Move
			moves [23]Move
		}
		return b.moves[:], b.refs[:]
	default:
		var b struct {
			refs  [26]*Move
			moves [26]Move
		}
		return b.moves[:], b.refs[:]
	}
}

func allocateFewMoves(n int) ([]Move, []*Move) {
	switch {
	case n <= 2:
		var b struct {
			refs  [2]*Move
			moves [2]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 4:
		var b struct {
			refs  [4]*Move
			moves [4]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 5:
		var b struct {
			refs  [5]*Move
			moves [5]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 7:
		var b struct {
			refs  [7]*Move
			moves [7]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 8:
		var b struct {
			refs  [8]*Move
			moves [8]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 10:
		var b struct {
			refs  [10]*Move
			moves [10]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 13:
		var b struct {
			refs  [13]*Move
			moves [13]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 14:
		var b struct {
			refs  [14]*Move
			moves [14]Move
		}
		return b.moves[:], b.refs[:]
	default:
		var b struct {
			refs  [16]*Move
			moves [16]Move
		}
		return b.moves[:], b.refs[:]
	}
}

func allocateManyMoves(n int) ([]Move, []*Move) {
	switch {
	case n <= 29:
		var b struct {
			refs  [29]*Move
			moves [29]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 32:
		var b struct {
			refs  [32]*Move
			moves [32]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 37:
		var b struct {
			refs  [37]*Move
			moves [37]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 40:
		var b struct {
			refs  [40]*Move
			moves [40]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 43:
		var b struct {
			refs  [43]*Move
			moves [43]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 46:
		var b struct {
			refs  [46]*Move
			moves [46]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 51:
		var b struct {
			refs  [51]*Move
			moves [51]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 63:
		var b struct {
			refs  [63]*Move
			moves [63]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 80:
		var b struct {
			refs  [80]*Move
			moves [80]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 104:
		var b struct {
			refs  [104]*Move
			moves [104]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 128:
		var b struct {
			refs  [128]*Move
			moves [128]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 160:
		var b struct {
			refs  [160]*Move
			moves [160]Move
		}
		return b.moves[:], b.refs[:]
	case n <= 224:
		var b struct {
			refs  [224]*Move
			moves [224]Move
		}
		return b.moves[:], b.refs[:]
	default:
		return make([]Move, n), make([]*Move, n)
	}
}
