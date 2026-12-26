package chess

import (
	"testing"
)

func TestPositionBinary(t *testing.T) {
	for _, fen := range validFENs {
		pos, err := decodeFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		b, err := pos.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		cp := &Position{}
		if err := cp.UnmarshalBinary(b); err != nil {
			t.Fatal(err)
		}
		if pos.String() != cp.String() {
			t.Fatalf("expected %s but got %s", pos.String(), cp.String())
		}
	}
}

func TestCastleRightsOrderAcrossUpdates(t *testing.T) {
	const fen = "r3k2r/8/8/8/8/8/8/R3K2R w qKkQ - 0 1"
	pos, err := decodeFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		from, to Square
		want     CastleRights
	}{
		{H1, H2, "qkQ"},
		{A8, A1, "k"}, // Removes both queen-side rights.
		{E1, E2, "k"},
		{E8, E7, "-"},
	} {
		pos = pos.Update(&Move{s1: tc.from, s2: tc.to})
		if got := pos.CastleRights(); got != tc.want {
			t.Fatalf("after %s%s got rights %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestLargeFENCounters(t *testing.T) {
	const fen = "4k2r/8/8/8/8/8/P7/4K2R b kK - 65535 65535"
	pos, err := decodeFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	next := pos.Update(&Move{s1: H8, s2: H7})
	const want = "4k3/7r/8/8/8/8/P7/4K2R w K - 65536 65536"
	if pos.String() != fen || next.String() != want || next.HalfMoveClock() != 65536 {
		t.Fatalf("counter overflow or parent changed: %s -> %s", pos, next)
	}
	decoded, err := decodeFEN(want)
	if err != nil || decoded.String() != want {
		t.Fatalf("large FEN did not round-trip: %v, %v", decoded, err)
	}
	afterPawn := decoded.Update(&Move{s1: A2, s2: A3})
	if got := afterPawn.String(); got != "4k3/7r/8/8/8/P7/8/4K2R b K - 0 65536" {
		t.Fatal(got)
	}
	// The existing binary format stores only one and two bytes respectively.
	data, err := next.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := decoded.UnmarshalBinary(data); err != nil {
		t.Fatal(err)
	}
	if decoded.HalfMoveClock() != 0 || decoded.fullMoveCount() != 0 || decoded.Hash() != next.Hash() {
		t.Fatal("binary counter widths changed or stale counters survived unmarshaling")
	}
}
