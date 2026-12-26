package chess

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestOverlappingBinaryMasks(t *testing.T) {
	// The binary format allows input that cannot be expressed in FEN.
	data := make([]byte, boardBytes)
	for _, p := range []Piece{WhiteRook, BlackBishop} {
		binary.BigEndian.PutUint64(data[8*(p-1):], uint64(bbForSquare(A1)))
	}
	var b Board
	if err := b.UnmarshalBinary(data); err != nil {
		t.Fatal(err)
	}
	if b.Piece(A1) != WhiteRook {
		t.Fatal("white must take precedence on an overlapping square")
	}
	next := b
	next.update(&Move{s1: A1, s2: A2}, WhiteRook)
	if next.Piece(A1) != BlackBishop || next.Piece(A2) != WhiteRook {
		t.Fatal("moving the rook must leave the bishop in place")
	}
	got, err := b.MarshalBinary()
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("original binary masks changed: %x (%v)", got, err)
	}
}

func TestBoardTextSerialization(t *testing.T) {
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR"
	b := &Board{}
	if err := b.UnmarshalText([]byte(fen)); err != nil {
		t.Fatal("recieved unexpected error", err)
	}
	txt, err := b.MarshalText()
	if err != nil {
		t.Fatal("recieved unexpected error", err)
	}
	if fen != string(txt) {
		t.Fatalf("fen expected board string %s but got %s", fen, string(txt))
	}
}

func TestBoardBinarySerialization(t *testing.T) {
	g := NewGame()
	board := g.Position().Board()
	b, err := board.MarshalBinary()
	if err != nil {
		t.Fatal("recieved unexpected error", err)
	}
	cpBoard := &Board{}
	err = cpBoard.UnmarshalBinary(b)
	if err != nil {
		t.Fatal("recieved unexpected error", err)
	}
	s := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR"
	if s != cpBoard.String() {
		t.Fatalf("expected board string %s but got %s", s, cpBoard.String())
	}
}

func TestBoardRotation(t *testing.T) {
	fens := []string{
		"RP4pr/NP4pn/BP4pb/QP4pq/KP4pk/BP4pb/NP4pn/RP4pr",
		"RNBKQBNR/PPPPPPPP/8/8/8/8/pppppppp/rnbkqbnr",
		"rp4PR/np4PN/bp4PB/kp4PK/qp4PQ/bp4PB/np4PN/rp4PR",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR",
	}
	g := NewGame()
	board := g.Position().Board()
	for i := 0; i < 4; i++ {
		board = board.Rotate()
		if fens[i] != board.String() {
			t.Fatalf("expected board string %s but got %s", fens[i], board.String())
		}
	}
}

func TestBoardFlip(t *testing.T) {
	g := NewGame()
	board := g.Position().Board()
	board = board.Flip(UpDown)
	b := "RNBQKBNR/PPPPPPPP/8/8/8/8/pppppppp/rnbqkbnr"
	if b != board.String() {
		t.Fatalf("expected board string %s but got %s", b, board.String())
	}
	board = board.Flip(UpDown)
	b = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR"
	if b != board.String() {
		t.Fatalf("expected board string %s but got %s", b, board.String())
	}
	board = board.Flip(LeftRight)
	b = "rnbkqbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBKQBNR"
	if b != board.String() {
		t.Fatalf("expected board string %s but got %s", b, board.String())
	}
	board = board.Flip(LeftRight)
	b = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR"
	if b != board.String() {
		t.Fatalf("expected board string %s but got %s", b, board.String())
	}
}

func TestBoardTranspose(t *testing.T) {
	g := NewGame()
	board := g.Position().Board()
	board = board.Transpose()
	b := "rp4PR/np4PN/bp4PB/qp4PQ/kp4PK/bp4PB/np4PN/rp4PR"
	if b != board.String() {
		t.Fatalf("expected board string %s but got %s", b, board.String())
	}
}
