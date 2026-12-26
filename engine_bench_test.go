package chess

import "testing"

func BenchmarkMoveGeneration(b *testing.B) {
	for i, name := range []string{"Start", "Kiwipete", "Endgame", "InCheck", "InCheckBlack", "Promotion", "Middlegame"} {
		b.Run(name, func(b *testing.B) {
			pos := *perfResults[i].pos
			pos.inCheck = isInCheck(&pos)
			b.ResetTimer()
			for n := 0; n < b.N; n++ {
				pos.validMoves = nil
				pos.ValidMoves()
			}
		})
	}
}

var benchmarkPosition *Position

func BenchmarkUpdate(b *testing.B) {
	pos := perfResults[1].pos
	moves := pos.ValidMoves()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkPosition = pos.Update(moves[i%len(moves)])
	}
}

func BenchmarkPerft(b *testing.B) {
	pos := StartingPosition()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if nodes := countPerftNodes(pos, 4); nodes != 197281 {
			b.Fatal(nodes)
		}
	}
}

func BenchmarkPlayGame(b *testing.B) {
	for i := 0; i < b.N; i++ {
		g := NewGame()
		for _, s := range []string{"e4", "e5", "Nf3", "Nc6", "Bb5", "a6", "Ba4", "Nf6", "O-O", "Be7"} {
			if err := g.MoveStr(s); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// Retaining the returned list exercises the heap allocation path as well as
// the immediate iteration measured by BenchmarkPerft.
var retainedMoves []*Move

func BenchmarkRetainedMoves(b *testing.B) {
	for i, name := range []string{"Start", "Kiwipete", "Endgame", "InCheck"} {
		b.Run(name, func(b *testing.B) {
			pos := *perfResults[i].pos
			pos.inCheck = isInCheck(&pos)
			b.ResetTimer()
			for n := 0; n < b.N; n++ {
				pos.validMoves = nil
				retainedMoves = pos.ValidMoves()
			}
		})
	}
}

func BenchmarkOpeningStatus(b *testing.B) {
	pos := StartingPosition()
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		pos.Status()
	}
}

func BenchmarkCachedList(b *testing.B) {
	for i, name := range []string{"Start", "Kiwipete", "Endgame", "InCheck"} {
		b.Run(name, func(b *testing.B) {
			pos := *perfResults[i].pos
			pos.inCheck = isInCheck(&pos)
			pos.ValidMoves()
			b.ResetTimer()
			for n := 0; n < b.N; n++ {
				retainedMoves = pos.ValidMoves()
			}
		})
	}
}

func BenchmarkRetainedSearch(b *testing.B) {
	for i, name := range []string{"Start", "Kiwipete", "Endgame", "InCheck"} {
		b.Run(name, func(b *testing.B) {
			pos := *perfResults[i].pos
			pos.inCheck = isInCheck(&pos)
			moves := pos.ValidMoves()
			b.ResetTimer()
			for n := 0; n < b.N; n++ {
				retainedMoves = pos.Update(moves[n%len(moves)]).ValidMoves()
			}
		})
	}
}

func BenchmarkLoadFEN(b *testing.B) {
	var pos Position
	text := []byte(startFEN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := pos.UnmarshalText(text); err != nil {
			b.Fatal(err)
		}
	}
}
