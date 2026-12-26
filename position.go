package chess

import (
	"crypto/md5"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
)

// Side represents a side of the board.
type Side int

const (
	// KingSide is the right side of the board from white's perspective.
	KingSide Side = iota + 1
	// QueenSide is the left side of the board from white's perspective.
	QueenSide
)

// CastleRights holds the state of both sides castling abilities.
type CastleRights string

// CanCastle returns true if the given color and side combination
// can castle, otherwise returns false.
func (cr CastleRights) CanCastle(c Color, side Side) bool {
	char := byte('k')
	if side == QueenSide {
		char = 'q'
	}
	if c == White {
		char -= 'a' - 'A'
	}
	return strings.IndexByte(string(cr), char) >= 0
}

// String implements the fmt.Stringer interface and returns
// a FEN compatible string.  Ex. KQq
func (cr CastleRights) String() string {
	return string(cr)
}

// Position represents the state of the game without reguard
// to its outcome.  Position is translatable to FEN notation.
type Position struct {
	board           *Board
	extra           *extendedFEN
	validMoves      []Move
	halfMoves       uint16
	fullMoves       uint16
	rights          uint8
	turn            Color
	enPassantSquare Square
	inCheck         bool
}

const (
	startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
)

// StartingPosition returns the starting position
// rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1
func StartingPosition() *Position {
	cp := new(positionWithBoard)
	cp.board = *initialPosition.board
	cp.position = *initialPosition
	cp.position.board = &cp.board
	return &cp.position
}

var initialPosition, _ = decodeFEN(startFEN)

// Allocate the new position and its independent board together.
type positionWithBoard struct {
	position Position
	board    Board
}

// Update returns a new position resulting from the given move.
// The move itself isn't validated, if validation is needed use
// Game's Move method.  This method is more performant for bots that
// rely on the ValidMoves because it skips redundant validation.
func (pos *Position) Update(m *Move) *Position {
	child := new(positionWithBoard)
	child.board = *pos.board
	next := &child.position
	b := &child.board
	next.board = b
	from, to := bbForSquare(m.s1), bbForSquare(m.s2)
	p := b.Piece(m.s1)
	next.rights = pos.rights &^ (rookRights[m.s1] | rookRights[m.s2] | kingRights[p])
	next.enPassantSquare = NoSquare
	half, full := int(pos.halfMoves), int(pos.fullMoves)
	if pos.extra != nil {
		half, full = pos.extra.half, pos.extra.full
	}
	if pos.turn == Black {
		full++
	}
	pt := p.Type()
	if pt == Pawn {
		next.enPassantSquare = pos.updateEnPassantSquare(from, to, m.s2)
		half = 0
	} else if m.HasTag(Capture) {
		half = 0
	} else {
		half++
	}
	next.halfMoves, next.fullMoves = uint16(half), uint16(full)
	if pos.extra != nil || uint(half|full) > 65535 {
		next.updateExtra(pos, half, full)
	}
	// Most moves only change two masks. Check occupancy directly because
	// Update also accepts unvalidated moves without the Capture tag.
	if (b.whiteSqs|b.blackSqs)&to == 0 && b.overlapping == nil &&
		pt > King && m.flags&^uint8(Check|Capture) == 0 {
		change := from | to
		b.pieces[pt-1] ^= change
		if p <= WhitePawn {
			b.whiteSqs ^= change
		} else {
			b.blackSqs ^= change
		}
	} else {
		b.update(m, p)
	}
	next.turn = pos.turn.Other()
	next.inCheck = m.HasTag(Check)
	return next
}

// ValidMoves returns a list of valid moves for the position.
func (pos *Position) ValidMoves() []*Move {
	moves := pos.validMoves
	var result []*Move
	if moves == nil {
		var tmp [80]Move
		legal, _ := pos.generate(tmp[:0], false)
		if len(legal) == 0 {
			pos.validMoves = []Move{}
			return nil
		}
		// Only the first caller gets the pointer array adjacent to the
		// moves. The cache never reads that array after publishing it.
		n := len(legal)
		moves, result = allocateMoves(n)
		moves = moves[:n:n]
		copy(moves, legal)
		pos.validMoves = moves
	} else {
		if len(moves) == 0 {
			return nil
		}
		result = make([]*Move, len(moves))
	}
	result = result[:len(moves):len(moves)]
	for i := range moves {
		result[i] = &moves[i]
	}
	return result
}

// Internal users need the move values alone, without the public pointer slice.
func (pos *Position) moves() []Move {
	if pos.validMoves == nil {
		var buf [64]Move
		legal, _ := pos.generate(buf[:0], false)
		pos.validMoves = append([]Move{}, legal...)
	}
	return pos.validMoves
}

// Status returns the position's status as one of the outcome methods.
// Possible returns values include Checkmate, Stalemate, and NoMethod.
func (pos *Position) Status() Method {
	if pos.validMoves == nil {
		var buf [12]Move
		if _, ok := pos.generate(buf[:0], true); ok {
			return NoMethod
		}
	} else if len(pos.validMoves) != 0 {
		return NoMethod
	}
	if pos.inCheck {
		return Checkmate
	}
	return Stalemate
}

// Board returns the position's board.
func (pos *Position) Board() *Board {
	return pos.board
}

// Turn returns the color to move next.
func (pos *Position) Turn() Color {
	return pos.turn
}

// HalfMoveClock returns the half-move clock (50-rule).
func (pos *Position) HalfMoveClock() int {
	if pos.extra != nil {
		return pos.extra.half
	}
	return int(pos.halfMoves)
}

// EnPassantSquare returns the en-passant square.
func (pos *Position) EnPassantSquare() Square {
	return pos.enPassantSquare
}

// CastleRights returns the castling rights of the position.
func (pos *Position) CastleRights() CastleRights {
	if pos.extra != nil {
		return pos.extra.rights
	}
	if pos.board == nil {
		return ""
	}
	return castleRightsByBits[pos.rights]
}

// String implements the fmt.Stringer interface and returns a
// string with the FEN format: rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1
func (pos *Position) String() string {
	return pos.fen(pos.enPassantSquare)
}

func (pos *Position) fen(ep Square) string {
	var s strings.Builder
	s.Grow(96)
	pos.board.writeFEN(&s)
	s.WriteByte(' ')
	s.WriteString(pos.turn.String())
	s.WriteByte(' ')
	s.WriteString(string(pos.CastleRights()))
	s.WriteByte(' ')
	if ep == NoSquare {
		s.WriteByte('-')
	} else {
		s.WriteString(ep.String())
	}
	s.WriteByte(' ')
	s.WriteString(strconv.Itoa(pos.HalfMoveClock()))
	s.WriteByte(' ')
	s.WriteString(strconv.Itoa(pos.fullMoveCount()))
	return s.String()
}

// XFENString() is similar to String() except that it returns a string with
// the X-FEN format
func (pos *Position) XFENString() string {
	ep := pos.enPassantSquare
	if ep != NoSquare {
		rank := Rank4
		if pos.turn == White {
			rank = Rank5
		}
		files := bbFiles[ep.File()]
		adjacent := (files&^bbFileA)<<1 | (files&^bbFileH)>>1
		if pos.board.side(pos.turn).pieces(Pawn)&adjacent&bbRanks[rank] == 0 {
			ep = NoSquare
		}
	}
	return pos.fen(ep)
}

// Hash returns a unique hash of the position
func (pos *Position) Hash() [16]byte {
	var data [positionBytes]byte
	pos.putBinary(data[:])
	return md5.Sum(data[:])
}

// MarshalText implements the encoding.TextMarshaler interface and
// encodes the position's FEN.
func (pos *Position) MarshalText() (text []byte, err error) {
	return []byte(pos.String()), nil
}

// UnmarshalText implements the encoding.TextUnarshaler interface and
// assumes the data is in the FEN format.
func (pos *Position) UnmarshalText(text []byte) error {
	cp, err := decodeFEN(string(text))
	if err != nil {
		return err
	}
	*pos = *cp
	pos.inCheck = isInCheck(pos)
	return nil
}

const (
	bitsCastleWhiteKing uint8 = 1 << iota
	bitsCastleWhiteQueen
	bitsCastleBlackKing
	bitsCastleBlackQueen
	bitsTurn
	bitsHasEnPassant
)

// MarshalBinary implements the encoding.BinaryMarshaler interface
func (pos *Position) MarshalBinary() (data []byte, err error) {
	data = make([]byte, positionBytes)
	pos.putBinary(data)
	return data, nil
}

const positionBytes = boardBytes + 5

func (pos *Position) putBinary(data []byte) {
	pos.board.putBinary(data)
	data[96] = byte(pos.halfMoves)
	binary.BigEndian.PutUint16(data[97:99], pos.fullMoves)
	data[99] = byte(pos.enPassantSquare)
	b := pos.rights
	if pos.turn == Black {
		b |= bitsTurn
	}
	if pos.enPassantSquare != NoSquare {
		b |= bitsHasEnPassant
	}
	data[100] = b
}

// UnmarshalBinary implements the encoding.BinaryMarshaler interface
func (pos *Position) UnmarshalBinary(data []byte) error {
	if len(data) != positionBytes {
		return errors.New("chess: position binary data should consist of 101 bytes")
	}
	board := &Board{}
	if err := board.UnmarshalBinary(data[:boardBytes]); err != nil {
		return err
	}
	pos.board = board
	pos.validMoves = nil
	pos.halfMoves = uint16(data[96])
	pos.fullMoves = binary.BigEndian.Uint16(data[97:99])
	pos.enPassantSquare = Square(data[99])
	b := data[100]
	pos.rights = b & 15
	pos.extra = nil
	pos.turn = White
	if b&bitsTurn != 0 {
		pos.turn = Black
	}
	if b&bitsHasEnPassant == 0 {
		pos.enPassantSquare = NoSquare
	}
	pos.inCheck = isInCheck(pos)
	return nil
}

// Indexed by the four low bits in the binary position format.
var castleRightsByBits = [...]CastleRights{
	"-", "K", "Q", "KQ", "k", "Kk", "Qk", "KQk",
	"q", "Kq", "Qq", "KQq", "kq", "Kkq", "Qkq", "KQkq",
}

func (cr CastleRights) bits() uint8 {
	var mask uint8
	for i := 0; i < len(cr); i++ {
		switch cr[i] {
		case 'K':
			mask |= bitsCastleWhiteKing
		case 'Q':
			mask |= bitsCastleWhiteQueen
		case 'k':
			mask |= bitsCastleBlackKing
		case 'q':
			mask |= bitsCastleBlackQueen
		}
	}
	return mask
}

var rookRights = [64]uint8{
	H1: bitsCastleWhiteKing, A1: bitsCastleWhiteQueen,
	H8: bitsCastleBlackKing, A8: bitsCastleBlackQueen,
}

var kingRights = [BlackPawn + 1]uint8{
	WhiteKing: bitsCastleWhiteKing | bitsCastleWhiteQueen,
	BlackKing: bitsCastleBlackKing | bitsCastleBlackQueen,
}

// Preserve unusually large FEN counters and noncanonical castling order
// without reserving full-width counters and a string in every node.
type extendedFEN struct {
	half, full int
	rights     CastleRights
}

func (pos *Position) fullMoveCount() int {
	if pos.extra != nil {
		return pos.extra.full
	}
	return int(pos.fullMoves)
}

func (pos *Position) updateExtra(parent *Position, half, full int) {
	cr := parent.CastleRights()
	if pos.rights != parent.rights {
		for i, c := range "KQkq" {
			if pos.rights&(1<<uint(i)) == 0 {
				cr = CastleRights(strings.ReplaceAll(string(cr), string(c), ""))
			}
		}
	}
	if cr == "" {
		cr = "-"
	}
	if cr != castleRightsByBits[pos.rights] || int(pos.halfMoves) != half || int(pos.fullMoves) != full {
		pos.extra = &extendedFEN{half, full, cr}
	}
}

func (pos *Position) updateEnPassantSquare(from, to bitboard, dest Square) Square {
	if pos.turn == White && from&bbRank2 != 0 && to&bbRank4 != 0 {
		return dest - 8
	}
	if pos.turn == Black && from&bbRank7 != 0 && to&bbRank5 != 0 {
		return dest + 8
	}
	return NoSquare
}

func (pos *Position) samePosition(pos2 *Position) bool {
	return pos.board.pieces == pos2.board.pieces &&
		pos.board.whiteSqs == pos2.board.whiteSqs &&
		pos.board.blackSqs == pos2.board.blackSqs &&
		(pos.board.overlapping == pos2.board.overlapping ||
			(pos.board.overlapping != nil && pos2.board.overlapping != nil && *pos.board.overlapping == *pos2.board.overlapping)) &&
		pos.turn == pos2.turn &&
		pos.CastleRights() == pos2.CastleRights() &&
		pos.enPassantSquare == pos2.enPassantSquare
}
