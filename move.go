package chess

// A MoveTag represents a notable consequence of a move.
type MoveTag uint16

const (
	// KingSideCastle indicates that the move is a king side castle.
	KingSideCastle MoveTag = 1 << iota
	// QueenSideCastle indicates that the move is a queen side castle.
	QueenSideCastle
	// Capture indicates that the move captures a piece.
	Capture
	// EnPassant indicates that the move captures via en passant.
	EnPassant
	// Check indicates that the move puts the opposing player in check.
	Check
)

// A Move is the movement of a piece from one square to another.
type Move struct {
	s1    Square
	s2    Square
	flags uint8
}

// The five move tags occupy the low bits, leaving three for the promotion.
const promoShift = 5
const tagMask = 1<<promoShift - 1

func promotionBits(pt PieceType) uint8 { return uint8(pt) << promoShift }

// String returns a string useful for debugging.  String doesn't return
// algebraic notation.
func (m *Move) String() string {
	return m.s1.String() + m.s2.String() + m.Promo().String()
}

// S1 returns the origin square of the move.
func (m *Move) S1() Square {
	return m.s1
}

// S2 returns the destination square of the move.
func (m *Move) S2() Square {
	return m.s2
}

// Promo returns promotion piece type of the move.
func (m *Move) Promo() PieceType {
	return PieceType(m.flags >> promoShift)
}

// HasTag returns true if the move contains the MoveTag given.
func (m *Move) HasTag(tag MoveTag) bool {
	return (tag & MoveTag(m.flags&tagMask)) > 0
}

func (m *Move) addTag(tag MoveTag) {
	m.flags |= uint8(tag) & tagMask
}

type moveSlice []Move

func (a moveSlice) find(m *Move) *Move {
	if m == nil {
		return nil
	}
	for i := range a {
		move := &a[i]
		if move.s1 == m.s1 && move.s2 == m.s2 && move.Promo() == m.Promo() {
			return move
		}
	}
	return nil
}
