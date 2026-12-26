package chess

import (
	"fmt"
	"strconv"
	"strings"
)

// splitFEN fills fixed-size fields without allocating a slice of substrings.
func splitFEN(s string, sep byte, fields []string) bool {
	for i := 0; i < len(fields)-1; i++ {
		n := strings.IndexByte(s, sep)
		if n < 0 {
			return false
		}
		fields[i], s = s[:n], s[n+1:]
	}
	fields[len(fields)-1] = s
	return strings.IndexByte(s, sep) < 0
}

// Decodes FEN notation into a GameState.  An error is returned
// if there is a parsing error.  FEN notation format:
// rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1
func decodeFEN(fen string) (*Position, error) {
	fen = strings.TrimSpace(fen)
	var parts [6]string
	if !splitFEN(fen, ' ', parts[:]) {
		return nil, fmt.Errorf("chess: fen invalid notation %s must have 6 sections", fen)
	}
	child := new(positionWithBoard)
	if err := parseFENBoard(&child.board, parts[0]); err != nil {
		return nil, err
	}
	turn, ok := fenTurnMap[parts[1]]
	if !ok {
		return nil, fmt.Errorf("chess: fen invalid turn %s", parts[1])
	}
	rights, err := formCastleRights(parts[2])
	if err != nil {
		return nil, err
	}
	sq, err := formEnPassant(parts[3])
	if err != nil {
		return nil, err
	}
	halfMoveClock, err := strconv.Atoi(parts[4])
	if err != nil || halfMoveClock < 0 {
		return nil, fmt.Errorf("chess: fen invalid half move clock %s", parts[4])
	}
	moveCount, err := strconv.Atoi(parts[5])
	if err != nil || moveCount < 1 {
		return nil, fmt.Errorf("chess: fen invalid move count %s", parts[5])
	}
	pos := &child.position
	*pos = Position{
		board:           &child.board,
		turn:            turn,
		rights:          rights.bits(),
		enPassantSquare: sq,
		halfMoves:       uint16(halfMoveClock),
		fullMoves:       uint16(moveCount),
	}
	if castleRightsByBits[pos.rights] != rights || halfMoveClock > 65535 || moveCount > 65535 {
		pos.extra = &extendedFEN{halfMoveClock, moveCount, rights}
	}
	return pos, nil
}

// parseFENBoard populates a fresh board from the first FEN field.
func parseFENBoard(b *Board, boardStr string) error {
	var rankStrs [8]string
	if !splitFEN(boardStr, '/', rankStrs[:]) {
		return fmt.Errorf("chess: fen invalid board %s", boardStr)
	}

	for i, row := range rankStrs {
		file := 0
		for _, c := range row {
			if c >= '0' && c <= '9' {
				file += int(c - '0')
				continue
			}
			if c > 127 || fenPiece[c] == NoPiece {
				return &strconv.NumError{Func: "Atoi", Num: string(c), Err: strconv.ErrSyntax}
			}
			if file >= 8 {
				return fmt.Errorf("chess: fen invalid rank %s", row)
			}
			b.place(fenPiece[c], bbForSquare(NewSquare(File(file), Rank(7-i))))
			file++
		}
		if file != 8 {
			return fmt.Errorf("chess: fen invalid rank %s", row)
		}
	}
	b.refresh()
	return nil
}

const fenPieces = " KQRBNPkqrbnp"

var fenPiece = func() [128]Piece {
	var pieces [128]Piece
	for p := WhiteKing; p <= BlackPawn; p++ {
		pieces[fenPieces[p]] = p
	}
	return pieces
}()

func formCastleRights(castleStr string) (CastleRights, error) {
	// Reject duplicate rights.
	for _, s := range []string{"K", "Q", "k", "q", "-"} {
		if strings.Count(castleStr, s) > 1 {
			return "-", fmt.Errorf("chess: fen invalid castle rights %s", castleStr)
		}
	}
	for _, r := range castleStr {
		switch r {
		case 'K', 'Q', 'k', 'q', '-':
		default:
			return "-", fmt.Errorf("chess: fen invalid castle rights %s", castleStr)
		}
	}
	return CastleRights(castleStr), nil
}

func formEnPassant(enPassant string) (Square, error) {
	if enPassant == "-" {
		return NoSquare, nil
	}
	sq, ok := parseSquare(enPassant)
	if !ok || !(sq.Rank() == Rank3 || sq.Rank() == Rank6) {
		return NoSquare, fmt.Errorf("chess: fen invalid En Passant square %s", enPassant)
	}
	return sq, nil
}

var (
	fenTurnMap = map[string]Color{
		"w": White,
		"b": Black,
	}
)
