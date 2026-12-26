package chess

import (
	"fmt"
	"testing"
)

func TestSpecialMoveTags(t *testing.T) {
	for _, tc := range []struct {
		fen, move string
		tags      MoveTag
	}{
		// Promotion clears the file between the new piece and the king.
		{"8/5P2/3PK3/8/8/5k2/8/8 w - - 1 29", "f7f8r", Check},
		{"8/5P2/3PK3/8/8/5k2/8/8 w - - 1 29", "f7f8b", 0},
		{"4k3/8/8/8/8/8/4B3/K3R3 w - - 0 1", "e2d3", Check},
		{"8/8/8/RPp4k/8/8/8/7K w - c6 0 1", "b5c6", EnPassant | Check},
		{"8/8/8/3pP3/4K3/8/8/k7 w - d6 0 1", "e5d6", EnPassant},
		{"5k2/8/8/8/8/8/8/4K2R w K - 0 1", "e1g1", KingSideCastle | Check},
	} {
		pos := &Position{}
		if err := pos.UnmarshalText([]byte(tc.fen)); err != nil {
			t.Fatal(err)
		}
		var found *Move
		for _, m := range pos.ValidMoves() {
			if m.String() == tc.move {
				found = m
				break
			}
		}
		if found == nil || MoveTag(found.flags&tagMask) != tc.tags {
			t.Errorf("%s in %s: expected tags %d, got %#v", tc.move, tc.fen, tc.tags, found)
		}
	}
}

func TestLegalMoveOrder(t *testing.T) {
	for _, tc := range []struct{ fen, want string }{
		// En passant would expose the king to the rook.
		{"8/8/8/KPp4r/8/8/8/7k w - c6 0 1", "[a5a4 a5a6 a5b6 b5b6]"},
		// Double check allows only king moves.
		{"4r2k/8/8/8/1b6/8/8/R3K3 w Q - 0 1", "[e1d1 e1f1 e1f2]"},
		{"8/5P2/3PK3/8/8/5k2/8/8 w - - 1 29", "[e6d5 e6e5 e6f5 e6f6 e6d7 e6e7 d6d7 f7f8q f7f8r f7f8b f7f8n]"},
	} {
		pos := &Position{}
		if err := pos.UnmarshalText([]byte(tc.fen)); err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(pos.ValidMoves()); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.fen, got, tc.want)
		}
	}
}

func TestMoveCacheIsolation(t *testing.T) {
	pos := StartingPosition()
	moves := pos.ValidMoves()
	first := moves[0]
	moves[0] = nil
	if got := pos.ValidMoves()[0]; got != first {
		t.Fatal("caller modified the cached move list")
	}
	next := pos.Update(first)
	if pos.String() != startFEN || next.Board() == pos.Board() {
		t.Fatal("update must leave the parent board independent")
	}
	// Exercise a much larger list after replacing the original position.
	const crowded = "7k/2Q5/4Q3/6Q1/1Q6/3Q4/5Q2/K7 w - - 0 1"
	if err := pos.UnmarshalText([]byte(crowded)); err != nil {
		t.Fatal(err)
	}
	if got := len(pos.ValidMoves()); got != 145 {
		t.Fatalf("got %d moves, want 145", got)
	}
	bin, err := StartingPosition().MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := pos.UnmarshalBinary(bin); err != nil {
		t.Fatal(err)
	}
	if got := len(pos.ValidMoves()); got != 20 || first.String() != "b1a3" {
		t.Fatal("unmarshaling reused stale moves or overwrote a previous move")
	}
	if got := fmt.Sprintf("%x", pos.Hash()); got != "7d40167984086d71b52831743e08b018" {
		t.Errorf("starting position hash changed to %s", got)
	}
}

func TestRetainedLists(t *testing.T) {
	for _, tc := range perfResults {
		pos := *tc.pos
		pos.validMoves = nil
		first := pos.ValidMoves()
		want := append([]*Move(nil), first...)
		second := pos.ValidMoves()
		first[0], first[1] = first[1], nil
		second[len(second)-1] = nil
		third := pos.ValidMoves()
		if len(third) != len(want) || second[0] != want[0] || first[len(first)-1] != want[len(want)-1] {
			t.Fatalf("returned lists share entries for %s", &pos)
		}
		for i, m := range want {
			if third[i] != m {
				t.Fatalf("cached move %d changed for %s", i, &pos)
			}
		}
	}
}

func TestRetainedMoveAllocations(t *testing.T) {
	pos := StartingPosition()
	var list []*Move
	allocs := testing.AllocsPerRun(100, func() {
		pos.validMoves = nil
		list = pos.ValidMoves()
	})
	if allocs > 1 || len(list) != 20 {
		t.Fatalf("retained %d moves with %.2f allocations, want 20 moves in one allocation", len(list), allocs)
	}
}

func TestEmptyMoveCache(t *testing.T) {
	for _, tc := range []struct {
		fen    string
		status Method
	}{
		{"7k/6Q1/5K2/8/8/8/8/8 b - - 0 1", Checkmate},
		{"7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", Stalemate},
	} {
		var pos Position
		if err := pos.UnmarshalText([]byte(tc.fen)); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			if pos.ValidMoves() != nil || pos.Status() != tc.status {
				t.Errorf("unexpected moves or status for %s on call %d", tc.fen, i+1)
			}
		}
	}
}

func TestQuietPushOrder(t *testing.T) {
	// Each starting pawn can be blocked, advance one square, or advance
	// one or two squares. Check every combination for both colors.
	for _, side := range []Color{White, Black} {
		start, step := A2, Square(8)
		if side == Black {
			start, step = A7, -8
		}
		for singles := 0; singles <= 255; singles++ {
			for doubles := singles; ; doubles = (doubles - 1) & singles {
				var one, two bitboard
				var want, got [16]Move
				n := 0
				for i := 0; i < 8; i++ {
					from := start + Square(i)
					var dest bitboard
					if singles&(1<<uint(i)) != 0 {
						one |= bbForSquare(from + step)
						dest |= bbForSquare(from + step)
					}
					if doubles&(1<<uint(i)) != 0 {
						two |= bbForSquare(from + 2*step)
						dest |= bbForSquare(from + 2*step)
					}
					for dest != 0 {
						want[n] = Move{s1: from, s2: dest.popSquare()}
						n++
					}
				}
				if len(appendPushes(got[:0], side, one, two)) != n || got != want {
					t.Fatalf("%s pushes out of order for singles %08b, doubles %08b", side, singles, doubles)
				}
				if doubles == 0 {
					break
				}
			}
		}
	}
}

func countPerftNodes(pos *Position, depth int) int {
	moves := pos.ValidMoves()
	if depth == 1 {
		return len(moves)
	}
	nodes := 0
	for _, m := range moves {
		nodes += countPerftNodes(pos.Update(m), depth-1)
	}
	return nodes
}

// Count leaves depth first so deeper reference checks do not retain the
// full tree of intermediate positions.
func TestDeeperPerft(t *testing.T) {
	if testing.Short() {
		t.Skip("deep move generation check")
	}
	for i, tc := range []struct{ depth, nodes int }{
		{5, 4865609}, {4, 4085603}, {6, 11030083}, {5, 15833292},
		{5, 15833292}, {4, 2103487}, {4, 3894594},
	} {
		pos := perfResults[i].pos
		if got := countPerftNodes(pos, tc.depth); got != tc.nodes {
			t.Errorf("%s at depth %d: got %d, want %d", pos, tc.depth, got, tc.nodes)
		}
	}
}

func TestAlgebraicRoundTrip(t *testing.T) {
	for _, tc := range perfResults {
		for _, m := range tc.pos.ValidMoves() {
			for _, notation := range []Notation{AlgebraicNotation{}, LongAlgebraicNotation{}} {
				s := notation.Encode(tc.pos, m)
				got, err := notation.Decode(tc.pos, s)
				if err != nil || got == nil || *got != *m {
					t.Fatalf("%s: %s encoded as %s, decoded as %v (%v)", tc.pos, m, s, got, err)
				}
			}
		}
	}
}

func TestPromotionChecks(t *testing.T) {
	for _, fen := range []string{
		"1r6/P7/8/8/5k2/8/8/6K1 w - - 0 1", // capture onto an open diagonal
		"8/8/2k5/8/8/8/1p6/3K4 b - - 0 1",  // black promotion
		"8/5P2/8/8/8/5k2/8/7K w - - 0 1",   // pawn clears its file
		"8/1P6/8/4b3/5k2/8/8/7K w - - 0 1", // blocked diagonal
		"8/1P1k4/8/8/8/8/8/K7 w - - 0 1",   // knight check
		"8/R2P3k/8/8/8/8/8/K7 w - - 0 1",   // discovered check
	} {
		pos := &Position{}
		if err := pos.UnmarshalText([]byte(fen)); err != nil {
			t.Fatal(err)
		}
		for _, m := range pos.ValidMoves() {
			if m.Promo() != NoPieceType && m.HasTag(Check) != isInCheck(pos.Update(m)) {
				t.Errorf("wrong check tag for %s in %s", m, fen)
			}
		}
	}
}
