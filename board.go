package chess

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"strings"
)

// A Board represents a chess board and its relationship between squares and pieces.
type Board struct {
	overlapping *overlapMasks
	// Indexed by PieceType - 1. Intersect with whiteSqs or blackSqs for a color.
	pieces             [Pawn]bitboard
	whiteSqs, blackSqs bitboard
	whiteKingSq        Square
	blackKingSq        Square
}

// Binary boards can describe several pieces on one square. Keep the
// original masks for those inputs only. Once installed they are immutable.
type pieceMasks [BlackPawn + 1]bitboard
type overlapMasks struct{ white, black [Pawn]bitboard }

func (o *overlapMasks) piece(p Piece) bitboard {
	if p <= WhitePawn {
		return o.white[p-1]
	}
	return o.black[p-BlackKing]
}

func (b *Board) place(p Piece, mask bitboard) {
	b.pieces[p.Type()-1] |= mask
	if p.Color() == White {
		b.whiteSqs |= mask
	} else {
		b.blackSqs |= mask
	}
}

func (b *Board) mask(p Piece) bitboard {
	if b.overlapping != nil {
		return b.overlapping.piece(p)
	}
	if p.Color() == White {
		return b.pieces[p.Type()-1] & b.whiteSqs
	}
	return b.pieces[p.Type()-1] & b.blackSqs
}

// NewBoard returns a board from a square to piece mapping.
func NewBoard(m map[Square]Piece) *Board {
	b := &Board{}
	for sq, p := range m {
		if sq >= A1 && sq <= H8 && p >= WhiteKing && p <= BlackPawn {
			b.place(p, bbForSquare(sq))
		}
	}
	b.refresh()
	return b
}

// SquareMap returns a mapping of squares to pieces.  A square is only added to the map if it is occupied.
func (b *Board) SquareMap() map[Square]Piece {
	m := make(map[Square]Piece, bits.OnesCount64(uint64(b.whiteSqs|b.blackSqs)))
	for p := BlackPawn; p >= WhiteKing; p-- {
		for bb := b.mask(p); bb != 0; {
			m[bb.popSquare()] = p
		}
	}
	return m
}

// Rotate rotates the board 90 degrees clockwise.
func (b *Board) Rotate() *Board {
	return b.Flip(UpDown).Transpose()
}

// FlipDirection is the direction for the Board.Flip method
type FlipDirection int

const (
	// UpDown flips the board's rank values
	UpDown FlipDirection = iota
	// LeftRight flips the board's file values
	LeftRight
)

// Flip flips the board over the vertical or hoizontal
// center line.
func (b *Board) Flip(fd FlipDirection) *Board {
	m := map[Square]Piece{}
	for sq := 0; sq < numOfSquaresInBoard; sq++ {
		var mv Square
		switch fd {
		case UpDown:
			file := Square(sq).File()
			rank := Rank(7 - Square(sq).Rank())
			mv = NewSquare(file, rank)
		case LeftRight:
			file := File(7 - Square(sq).File())
			rank := Square(sq).Rank()
			mv = NewSquare(file, rank)
		}
		m[mv] = b.Piece(Square(sq))
	}
	return NewBoard(m)
}

// Transpose flips the board over the A8 to H1 diagonal.
func (b *Board) Transpose() *Board {
	m := map[Square]Piece{}
	for sq := 0; sq < numOfSquaresInBoard; sq++ {
		file := File(7 - Square(sq).Rank())
		rank := Rank(7 - Square(sq).File())
		mv := NewSquare(file, rank)
		m[mv] = b.Piece(Square(sq))
	}
	return NewBoard(m)
}

// Draw returns visual representation of the board useful for debugging.
func (b *Board) Draw() string {
	s := "\n A B C D E F G H\n"
	for r := 7; r >= 0; r-- {
		s += Rank(r).String()
		for f := 0; f < numOfSquaresInRow; f++ {
			p := b.Piece(NewSquare(File(f), Rank(r)))
			if p == NoPiece {
				s += "-"
			} else {
				s += p.String()
			}
			s += " "
		}
		s += "\n"
	}
	return s
}

// String implements the fmt.Stringer interface and returns
// a string in the FEN board format: rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR
func (b *Board) String() string {
	var fen strings.Builder
	fen.Grow(71)
	b.writeFEN(&fen)
	return fen.String()
}

func (b *Board) writeFEN(fen *strings.Builder) {
	for rank := Rank8; rank >= Rank1; rank-- {
		empty := byte(0)
		for file := FileA; file <= FileH; file++ {
			p := b.Piece(NewSquare(file, rank))
			if p == NoPiece {
				empty++
				continue
			}
			if empty != 0 {
				fen.WriteByte('0' + empty)
				empty = 0
			}
			fen.WriteByte(fenPieces[p])
		}
		if empty != 0 {
			fen.WriteByte('0' + empty)
		}
		if rank != Rank1 {
			fen.WriteByte('/')
		}
	}
}

// Piece returns the piece for the given square.
func (b *Board) Piece(sq Square) Piece {
	mask := bbForSquare(sq)
	if b.overlapping != nil {
		for _, p := range [...]Piece{
			WhitePawn, WhiteKnight, WhiteBishop, WhiteRook, WhiteQueen, WhiteKing,
			BlackPawn, BlackKnight, BlackBishop, BlackRook, BlackQueen, BlackKing,
		} {
			if b.overlapping.piece(p)&mask != 0 {
				return p
			}
		}
		return NoPiece
	}
	base := NoPiece
	if b.whiteSqs&mask == 0 {
		if b.blackSqs&mask == 0 {
			return NoPiece
		}
		base = BlackKing - WhiteKing
	}
	switch {
	case b.pieces[Pawn-1]&mask != 0:
		return base + WhitePawn
	case b.pieces[Knight-1]&mask != 0:
		return base + WhiteKnight
	case b.pieces[Bishop-1]&mask != 0:
		return base + WhiteBishop
	case b.pieces[Rook-1]&mask != 0:
		return base + WhiteRook
	case b.pieces[Queen-1]&mask != 0:
		return base + WhiteQueen
	default:
		return base + WhiteKing
	}
}

// MarshalText implements the encoding.TextMarshaler interface and returns
// a string in the FEN board format: rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR
func (b *Board) MarshalText() (text []byte, err error) {
	return []byte(b.String()), nil
}

// UnmarshalText implements the encoding.TextUnarshaler interface and takes
// a string in the FEN board format: rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR
func (b *Board) UnmarshalText(text []byte) error {
	var cp Board
	if err := parseFENBoard(&cp, string(text)); err != nil {
		return err
	}
	*b = cp
	return nil
}

// MarshalBinary implements the encoding.BinaryMarshaler interface and returns
// the bitboard representations as a array of bytes.  Bitboads are encoded
// in the following order: WhiteKing, WhiteQueen, WhiteRook, WhiteBishop, WhiteKnight
// WhitePawn, BlackKing, BlackQueen, BlackRook, BlackBishop, BlackKnight, BlackPawn
func (b *Board) MarshalBinary() (data []byte, err error) {
	data = make([]byte, boardBytes)
	b.putBinary(data)
	return data, nil
}

const boardBytes = 12 * 8

func (b *Board) putBinary(data []byte) {
	if b.overlapping != nil {
		for p := WhiteKing; p <= BlackPawn; p++ {
			binary.BigEndian.PutUint64(data[8*(p-1):], uint64(b.overlapping.piece(p)))
		}
		return
	}
	for i, mask := range b.pieces {
		binary.BigEndian.PutUint64(data[8*i:], uint64(mask&b.whiteSqs))
		binary.BigEndian.PutUint64(data[boardBytes/2+8*i:], uint64(mask&b.blackSqs))
	}
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface and parses
// the bitboard representations as a array of bytes.  Bitboads are decoded
// in the following order: WhiteKing, WhiteQueen, WhiteRook, WhiteBishop, WhiteKnight
// WhitePawn, BlackKing, BlackQueen, BlackRook, BlackBishop, BlackKnight, BlackPawn
func (b *Board) UnmarshalBinary(data []byte) error {
	if len(data) != boardBytes {
		return errors.New("chess: invalid number of bytes for board unmarshal binary")
	}
	var masks pieceMasks
	for p := WhiteKing; p <= BlackPawn; p++ {
		masks[p] = bitboard(binary.BigEndian.Uint64(data[8*(p-1):]))
	}
	b.setMasks(masks)
	b.refresh()
	return nil
}

func (b *Board) setMasks(masks pieceMasks) {
	b.pieces = [Pawn]bitboard{}
	b.whiteSqs, b.blackSqs = 0, 0
	b.overlapping = nil
	for p := WhiteKing; p <= BlackPawn; p++ {
		if masks[p]&(b.whiteSqs|b.blackSqs) != 0 && b.overlapping == nil {
			b.overlapping = new(overlapMasks)
			copy(b.overlapping.white[:], masks[WhiteKing:BlackKing])
			copy(b.overlapping.black[:], masks[BlackKing:])
		}
		b.place(p, masks[p])
	}
}

func (b *Board) update(m *Move, p1 Piece) {
	from, to := bbForSquare(m.s1), bbForSquare(m.s2)
	if b.overlapping != nil || (m.HasTag(KingSideCastle|QueenSideCastle) && b.castleTargetOccupied(m, p1)) {
		b.updateExpanded(m, p1)
	} else {
		own, enemy := &b.whiteSqs, &b.blackSqs
		if p1 > WhitePawn {
			own, enemy = enemy, own
		}
		// Update accepts unvalidated moves that may omit the Capture tag.
		if (b.whiteSqs|b.blackSqs)&to != 0 {
			b.pieces[b.Piece(m.s2).Type()-1] &^= to
			b.whiteSqs &^= to
			b.blackSqs &^= to
		}
		if p1 != NoPiece {
			*own = *own&^from | to
			pt := p1.Type()
			b.pieces[pt-1] &^= from
			if m.Promo() != NoPieceType {
				pt = m.Promo()
			}
			b.pieces[pt-1] |= to
		}
		if m.HasTag(EnPassant) {
			captured := to << 8
			if p1.Color() != White {
				captured = to >> 8
			}
			captured &= b.pieces[Pawn-1] & *enemy
			*enemy &^= captured
			b.pieces[Pawn-1] &^= captured
		}
		if m.HasTag(KingSideCastle|QueenSideCastle) && p1 != NoPiece {
			start := A1
			if p1 > WhitePawn {
				start = A8
			}
			rookFrom, rookTo := start, start+3
			if m.HasTag(KingSideCastle) {
				rookFrom, rookTo = start+7, start+5
			}
			source := bbForSquare(rookFrom) & *own & b.pieces[Rook-1]
			target := bbForSquare(rookTo)
			b.pieces[Rook-1] = b.pieces[Rook-1]&^source | target
			*own = *own&^source | target
		}
	}
	if m.s1 == b.whiteKingSq {
		b.whiteKingSq = m.s2
	} else if m.s1 == b.blackKingSq {
		b.blackKingSq = m.s2
	}
}

// An unvalidated castle may place a rook on an occupied square.
func (b *Board) castleTargetOccupied(m *Move, p Piece) bool {
	sq := D1
	if m.HasTag(KingSideCastle) {
		sq = F1
	}
	if p > WhitePawn {
		sq += 56
	}
	return (b.whiteSqs | b.blackSqs).Occupied(sq)
}

// Keep distinct pieces on overlapping squares when updating analysis boards.
func (b *Board) updateExpanded(m *Move, p1 Piece) {
	var pieces pieceMasks
	for p := WhiteKing; p <= BlackPawn; p++ {
		pieces[p] = b.mask(p)
	}
	from, to := bbForSquare(m.s1), bbForSquare(m.s2)
	// Update also accepts unvalidated moves, so do not rely on the Capture tag.
	if (b.whiteSqs|b.blackSqs)&to != 0 {
		pieces[b.Piece(m.s2)] &^= to
	}
	if p1 != NoPiece {
		if m.Promo() == NoPieceType {
			pieces[p1] = pieces[p1]&^from | to
		} else {
			pieces[p1] &^= from
			pieces[NewPiece(m.Promo(), p1.Color())] |= to
		}
	}
	if m.HasTag(EnPassant) {
		if p1.Color() == White {
			pieces[BlackPawn] &^= to << 8
		} else {
			pieces[WhitePawn] &^= to >> 8
		}
	}
	if m.HasTag(KingSideCastle|QueenSideCastle) && p1 != NoPiece {
		rook, start := WhiteRook, A1
		if p1.Color() == Black {
			rook, start = BlackRook, A8
		}
		if m.HasTag(KingSideCastle) {
			pieces[rook] = pieces[rook]&^bbForSquare(start+7) | bbForSquare(start+5)
		} else {
			pieces[rook] = pieces[rook]&^bbForSquare(start) | bbForSquare(start+3)
		}
	}
	b.setMasks(pieces)
}

func (b *Board) refresh() {
	// A missing king has no set bits, yielding NoSquare.
	b.whiteKingSq = 63 - Square(bits.TrailingZeros64(uint64(b.mask(WhiteKing))))
	b.blackKingSq = 63 - Square(bits.TrailingZeros64(uint64(b.mask(BlackKing))))
}

func (b *Board) hasSufficientMaterial() bool {
	// queen, rook, or pawn exist
	if b.pieces[Queen-1]|b.pieces[Rook-1]|b.pieces[Pawn-1] > 0 {
		return true
	}
	// if king is missing then it is a test
	if b.mask(WhiteKing) == 0 || b.mask(BlackKing) == 0 {
		return true
	}
	knights := b.pieces[Knight-1]
	bishops := b.pieces[Bishop-1]
	if knights != 0 {
		return bishops != 0 || knights&(knights-1) != 0
	}
	// Bishops alone need access to both square colors.
	const dark bitboard = 0xaa55aa55aa55aa55
	return bishops&dark != 0 && bishops&^dark != 0
}
