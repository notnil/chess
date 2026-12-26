package chess

import "math/bits"

// The highest bit represents A1. Taking it first preserves square order.
func (bb *bitboard) popSquare() Square {
	sq := Square(bits.LeadingZeros64(uint64(*bb)))
	*bb &^= bbForSquare(sq)
	return sq
}

// The two colors normally share the same piece-type masks.
type sidePieces struct {
	types   *[Pawn]bitboard
	squares bitboard
}

func (s sidePieces) pieces(pt PieceType) bitboard { return s.types[pt-1] & s.squares }

func (b *Board) side(c Color) sidePieces {
	s := sidePieces{&b.pieces, b.whiteSqs}
	if c == Black {
		s.squares = b.blackSqs
	}
	if b.overlapping != nil {
		if c == White {
			s.types = &b.overlapping.white
		} else {
			s.types = &b.overlapping.black
		}
	}
	return s
}

func (b *Board) kingSquare(c Color) Square {
	if c == White {
		return b.whiteKingSq
	}
	return b.blackKingSq
}

func isInCheck(pos *Position) bool {
	sq := pos.board.kingSquare(pos.turn)
	return sq != NoSquare && squaresAreAttacked(pos, sq)
}

func squaresAreAttacked(pos *Position, squares ...Square) bool {
	enemy := pos.board.side(pos.turn.Other())
	for _, sq := range squares {
		if attacked(sq, pos.board.whiteSqs|pos.board.blackSqs, enemy, pos.turn) {
			return true
		}
	}
	return false
}

func (s sidePieces) shortRange(sq Square, turn Color) bitboard {
	return (bbKnightMoves[sq]&s.types[Knight-1] |
		bbKingMoves[sq]&s.types[King-1] |
		pawnAttacks[turn][sq]&s.types[Pawn-1]) & s.squares
}

// Trace attacks outwards from the target. A captured piece on the target
// itself cannot attack it, so the original piece sets work for king captures.
func attacked(sq Square, occupied bitboard, enemy sidePieces, turn Color) bool {
	if enemy.shortRange(sq, turn) != 0 {
		return true
	}
	rooks := (enemy.pieces(Rook) | enemy.pieces(Queen)) & bbRookMoves[sq]
	bishops := (enemy.pieces(Bishop) | enemy.pieces(Queen)) & bbBishopMoves[sq]
	return rooks != 0 && hvAttack(occupied, sq)&rooks != 0 ||
		bishops != 0 && diaAttack(occupied, sq)&bishops != 0
}

// kingThreats finds current checkers and single blockers on sliding attack
// lines. For our king these blockers may be pinned. For the other king they
// may give discovered check.
func kingThreats(sq Square, occupied bitboard, enemy sidePieces, turn Color) (checkers, blockers bitboard) {
	if sq == NoSquare {
		return 0, 0
	}
	checkers = enemy.shortRange(sq, turn)
	sliders := (enemy.pieces(Rook)|enemy.pieces(Queen))&bbRookMoves[sq] |
		(enemy.pieces(Bishop)|enemy.pieces(Queen))&bbBishopMoves[sq]
	for sliders != 0 {
		attacker := sliders.popSquare()
		obstacles := between[sq][attacker] & occupied
		if obstacles == 0 {
			checkers |= bbForSquare(attacker)
		} else if obstacles&(obstacles-1) == 0 {
			blockers |= obstacles
		}
	}
	return checkers, blockers
}

// Only called for two distinct squares on the same rank, file or diagonal.
func line(a, b Square) bitboard {
	switch {
	case a.Rank() == b.Rank():
		return bbRanks[a.Rank()]
	case a.File() == b.File():
		return bbFiles[a.File()]
	case bbDiagonals[a]&bbForSquare(b) != 0:
		return bbDiagonals[a]
	default:
		return bbAntiDiagonals[a]
	}
}

// generate appends legal moves in piece, origin and destination order.
// For Status, only the boolean result matters. Stop as soon as a legal
// move exists, before computing check tags or expanding promotions.
func (pos *Position) generate(moves []Move, first bool) ([]Move, bool) {
	b := pos.board
	us, them := pos.turn, pos.turn.Other()
	own, enemy := b.side(us), b.side(them)
	king, otherKing := b.kingSquare(us), b.kingSquare(them)
	occupied := b.whiteSqs | b.blackSqs
	targets := ^own.squares

	checkers, pinned := kingThreats(king, occupied, enemy, us)
	evasions := targets
	if checkers != 0 {
		// A non-king move must capture the checker or interpose.
		evasions = 0
		if checkers&(checkers-1) == 0 {
			evasions = checkers | between[king][bits.LeadingZeros64(uint64(checkers))]
		}
	}

	var ep bitboard
	if pos.enPassantSquare != NoSquare {
		ep = bbForSquare(pos.enPassantSquare) &^ occupied
	}
	// Compute unobstructed pushes for all pawns at once. Filter for
	// check evasions only after deriving the double pushes, since the
	// intermediate square need not block the check.
	pawns := own.pieces(Pawn)
	var pushes, doubles bitboard
	captures := enemy.squares | ep
	if us == White {
		pushes = pawns >> 8 &^ occupied
		doubles = (pushes & bbRank3) >> 8 &^ occupied
	} else {
		pushes = pawns << 8 &^ occupied
		doubles = (pushes & bbRank6) << 8 &^ occupied
	}
	pushes &= evasions
	doubles &= evasions
	if first && pushes&^ep != 0 && pinned&pawns == 0 {
		return nil, true
	}

	// A king or slider needs at least one adjacent non-friendly
	// square in a direction it can move. Find all such origins at once.
	horizontal := (targets&^bbFileA)<<1 | (targets&^bbFileH)>>1
	orthogonal := horizontal | targets<<8 | targets>>8
	diagonal := horizontal<<8 | horizontal>>8
	adjacent := orthogonal | diagonal
	mobile := [Knight + 1]bitboard{
		King: adjacent, Queen: adjacent, Rook: orthogonal,
		Bishop: diagonal, Knight: ^bitboard(0),
	}

	var checks [Pawn + 1]bitboard
	var discover, alreadyChecking bitboard
	if !first && otherKing != NoSquare {
		alreadyChecking, discover = kingThreats(otherKing, occupied, own, them)
		checks[King] = bbKingMoves[otherKing]
		checks[Knight] = bbKnightMoves[otherKing]
		checks[Pawn] = pawnAttacks[them][otherKing]
		// Blocked or absent sliders cannot give a direct check.
		queens := own.pieces(Queen) & adjacent
		if queens|own.pieces(Rook)&orthogonal != 0 {
			checks[Rook] = hvAttack(occupied, otherKing)
		}
		if queens|own.pieces(Bishop)&diagonal != 0 {
			checks[Bishop] = diaAttack(occupied, otherKing)
		}
		checks[Queen] = checks[Rook] | checks[Bishop]
	}
	for pt := King; pt <= Knight; pt++ {
		for origins := own.pieces(pt) & mobile[pt]; origins != 0; {
			from := origins.popSquare()
			var dest bitboard
			switch pt {
			case King:
				dest = bbKingMoves[from] & targets
				dest = safeKingMoves(dest, occupied&^bbForSquare(from), enemy, us, first)
			case Queen:
				dest = (diaAttack(occupied, from) | hvAttack(occupied, from)) & evasions
			case Rook:
				dest = hvAttack(occupied, from) & evasions
			case Bishop:
				dest = diaAttack(occupied, from) & evasions
			case Knight:
				dest = bbKnightMoves[from] & evasions
			}
			if pinned&bbForSquare(from) != 0 {
				dest &= line(king, from)
			}
			if dest == 0 {
				continue
			}
			if first {
				return nil, true
			}
			// In analysis positions the non-moving king can already be in check.
			if alreadyChecking != 0 {
				moves = pos.appendSpecial(moves, from, dest, pt)
				continue
			}
			check := checks[pt]
			if discover&bbForSquare(from) != 0 {
				check |= ^line(otherKing, from)
			}
			moves = appendTargets(moves, from, dest, occupied, check)
		}
	}
	// Work backwards from targets to skip blocked pawns before the loop.
	captureOrigins := pawns & pawnCaptures(captures, them)
	if !first && pawns != 0 && captureOrigins|checkers|alreadyChecking == 0 &&
		pawns&(pinned|discover|bbRank1|bbRank8) == 0 &&
		(pushes|doubles)&(bbRank1|bbRank8|checks[Pawn]|ep) == 0 {
		moves = appendPushes(moves, us, pushes, doubles)
		pawns = 0
	} else if us == White {
		pawns = captureOrigins | pushes<<8 | doubles<<16
	} else {
		pawns = captureOrigins | pushes>>8 | doubles>>16
	}
	// Merge pushes and captures by origin to preserve the public move order.
	for pawns != 0 {
		from := pawns.popSquare()
		fromBB := bbForSquare(from)
		dest := pawnAttacks[us][from] & captures
		if us == White {
			dest |= (fromBB>>8)&pushes | (fromBB>>16)&doubles
		} else {
			dest |= (fromBB<<8)&pushes | (fromBB<<16)&doubles
		}
		// En passant can both evade a check and expose a new one by
		// removing a piece from a third square. Verify it on the updated board.
		enPassant := dest & ep
		dest &= evasions
		if pinned&fromBB != 0 {
			dest &= line(king, from)
		}
		dest |= enPassant
		if dest == 0 {
			continue
		}
		if enPassant != 0 || alreadyChecking != 0 {
			n := len(moves)
			moves = pos.appendSpecial(moves, from, dest, Pawn)
			if first && len(moves) > n {
				return nil, true
			}
			continue
		}
		if first {
			return nil, true
		}
		var discovered bitboard
		if discover&fromBB != 0 {
			discovered = ^line(otherKing, from)
		}
		if dest&(bbRank1|bbRank8) != 0 {
			moves = appendPromotions(moves, from, dest, occupied, otherKing, discovered)
			continue
		}
		check := checks[Pawn] | discovered
		moves = appendTargets(moves, from, dest, occupied, check)
	}
	if pos.rights != 0 && !pos.inCheck {
		moves = pos.castles(moves)
	}
	return moves, len(moves) != 0
}

func pawnCaptures(pawns bitboard, us Color) bitboard {
	if us == White {
		return (pawns&^bbFileA)>>7 | (pawns&^bbFileH)>>9
	}
	return (pawns&^bbFileA)<<9 | (pawns&^bbFileH)<<7
}

type pushGroup struct {
	moves [8]Move
	n     uint8
}

// Each half of a pawn's starting rank has four files. The low four bits
// of the index select single pushes and the high four select double pushes.
// Store the moves in ascending origin and then destination order.
var pushTable [2][2][256]pushGroup

func init() {
	for side := range pushTable {
		start, step := A2, Square(8)
		if side == 1 {
			start, step = A7, -8
		}
		for half := range pushTable[side] {
			for mask := range pushTable[side][half] {
				g := &pushTable[side][half][mask]
				for i := 0; i < 4; i++ {
					from := start + Square(half*4+i)
					bit := 8 >> uint(i)
					if mask&bit == 0 {
						continue
					}
					single := Move{s1: from, s2: from + step}
					double := Move{s1: from, s2: from + 2*step}
					canDouble := mask&(bit<<4) != 0
					if canDouble && step < 0 {
						g.moves[g.n] = double
						g.n++
					}
					g.moves[g.n] = single
					g.n++
					if canDouble && step > 0 {
						g.moves[g.n] = double
						g.n++
					}
				}
			}
		}
	}
}

func appendPushes(moves []Move, us Color, pushes, doubles bitboard) []Move {
	// White's starting rank precedes its advanced pawns. Black's comes last.
	if us == White {
		moves = appendRank(moves, &pushTable[0], uint8(pushes>>40), uint8(doubles>>32))
		for advanced := pushes &^ bbRank3; advanced != 0; {
			sq := advanced.popSquare()
			moves = append(moves, Move{s1: sq - 8, s2: sq})
		}
		return moves
	}
	for advanced := pushes &^ bbRank6; advanced != 0; {
		sq := advanced.popSquare()
		moves = append(moves, Move{s1: sq + 8, s2: sq})
	}
	return appendRank(moves, &pushTable[1], uint8(pushes>>16), uint8(doubles>>24))
}

func appendRank(moves []Move, table *[2][256]pushGroup, singles, doubles uint8) []Move {
	a := &table[0][singles>>4|doubles&0xf0]
	b := &table[1][singles&0xf|doubles<<4]
	moves = append(moves, a.moves[:a.n]...)
	return append(moves, b.moves[:b.n]...)
}

func safeKingMoves(dest, occupancyWithoutKing bitboard, enemy sidePieces, turn Color, first bool) bitboard {
	var safe bitboard
	for dest != 0 {
		to := dest.popSquare()
		if !attacked(to, occupancyWithoutKing|bbForSquare(to), enemy, turn) {
			safe |= bbForSquare(to)
			if first {
				break
			}
		}
	}
	return safe
}

// All four promotions have the same occupancy. Only the attack of the
// promoted piece differs. Remove the pawn before checking the line of sight.
func appendPromotions(moves []Move, from Square, dest, occupied bitboard, king Square, discovered bitboard) []Move {
	occupied &^= bbForSquare(from)
	for dest != 0 {
		to := dest.popSquare()
		target := bbForSquare(to)
		var common, rook, bishop, knight uint8
		if occupied&target != 0 {
			common = uint8(Capture)
		}
		if discovered&target != 0 {
			common |= uint8(Check)
		}
		if king != NoSquare {
			if between[king][to]&occupied == 0 {
				if bbRookMoves[king]&target != 0 {
					rook = uint8(Check)
				}
				if bbBishopMoves[king]&target != 0 {
					bishop = uint8(Check)
				}
			}
			if bbKnightMoves[king]&target != 0 {
				knight = uint8(Check)
			}
		}
		moves = append(moves,
			Move{s1: from, s2: to, flags: promotionBits(Queen) | common | rook | bishop},
			Move{s1: from, s2: to, flags: promotionBits(Rook) | common | rook},
			Move{s1: from, s2: to, flags: promotionBits(Bishop) | common | bishop},
			Move{s1: from, s2: to, flags: promotionBits(Knight) | common | knight})
	}
	return moves
}

func (pos *Position) appendSpecial(moves []Move, from Square, dest bitboard, pt PieceType) []Move {
	for dest != 0 {
		to := dest.popSquare()
		m := Move{s1: from, s2: to}
		if (pos.board.whiteSqs | pos.board.blackSqs).Occupied(to) {
			m.flags = uint8(Capture)
		} else if pt == Pawn && to == pos.enPassantSquare {
			m.flags = uint8(EnPassant)
		}
		if pt == Pawn && bbForSquare(to)&(bbRank1|bbRank8) != 0 {
			// Vacating the pawn's origin may reveal a line to the new piece.
			for _, promo := range [...]PieceType{Queen, Rook, Bishop, Knight} {
				promoted := m
				promoted.flags |= promotionBits(promo)
				if pos.testMove(&promoted) {
					moves = append(moves, promoted)
				}
			}
		} else if pos.testMove(&m) {
			moves = append(moves, m)
		}
	}
	return moves
}

// testMove handles changes to multiple pieces using the ordinary board update.
func (pos *Position) testMove(m *Move) bool {
	b := *pos.board
	b.update(m, b.Piece(m.s1))
	next := Position{board: &b, turn: pos.turn}
	if isInCheck(&next) {
		return false
	}
	next.turn = next.turn.Other()
	if isInCheck(&next) {
		m.flags |= uint8(Check)
	}
	return true
}

func (pos *Position) castles(moves []Move) []Move {
	king := E1
	rights := pos.rights
	if pos.turn == Black {
		king = E8
		rights >>= 2
	}
	occ := (pos.board.whiteSqs | pos.board.blackSqs)
	if occ&(bbForSquare(king+1)|bbForSquare(king+2)) == 0 &&
		rights&bitsCastleWhiteKing != 0 &&
		!squaresAreAttacked(pos, king+1, king+2) {
		m := Move{s1: king, s2: king + 2, flags: uint8(KingSideCastle)}
		pos.testMove(&m)
		moves = append(moves, m)
	}
	if occ&(bbForSquare(king-1)|bbForSquare(king-2)|bbForSquare(king-3)) == 0 &&
		rights&bitsCastleWhiteQueen != 0 &&
		!squaresAreAttacked(pos, king-1, king-2) {
		m := Move{s1: king, s2: king - 2, flags: uint8(QueenSideCastle)}
		pos.testMove(&m)
		moves = append(moves, m)
	}
	return moves
}

// Pop each destination once, reusing its bit for both tags.
func appendTargets(moves []Move, from Square, dest, occupied, check bitboard) []Move {
	for dest != 0 {
		to := Square(bits.LeadingZeros64(uint64(dest)))
		toBB := bbForSquare(to)
		dest &^= toBB
		var tags uint8
		if occupied&toBB != 0 {
			tags |= uint8(Capture)
		}
		if check&toBB != 0 {
			tags |= uint8(Check)
		}
		moves = append(moves, Move{s1: from, s2: to, flags: tags})
	}
	return moves
}

func diaAttack(occupied bitboard, sq Square) bitboard {
	pos := bbForSquare(sq)
	dMask := bbDiagonals[sq]
	adMask := bbAntiDiagonals[sq]
	return linearAttack(occupied, pos, dMask) | linearAttack(occupied, pos, adMask)
}

func hvAttack(occupied bitboard, sq Square) bitboard {
	pos := bbForSquare(sq)
	rankMask := bbRanks[uint8(sq)>>3]
	fileMask := bbFiles[sq&7]
	return linearAttack(occupied, pos, rankMask) | linearAttack(occupied, pos, fileMask)
}

func linearAttack(occupied, pos, mask bitboard) bitboard {
	oInMask := occupied & mask
	return ((oInMask - 2*pos) ^ (oInMask.Reverse() - 2*pos.Reverse()).Reverse()) & mask
}

const (
	bbFileA bitboard = 9259542123273814144
	bbFileB bitboard = 4629771061636907072
	bbFileC bitboard = 2314885530818453536
	bbFileD bitboard = 1157442765409226768
	bbFileE bitboard = 578721382704613384
	bbFileF bitboard = 289360691352306692
	bbFileG bitboard = 144680345676153346
	bbFileH bitboard = 72340172838076673

	bbRank1 bitboard = 18374686479671623680
	bbRank2 bitboard = 71776119061217280
	bbRank3 bitboard = 280375465082880
	bbRank4 bitboard = 1095216660480
	bbRank5 bitboard = 4278190080
	bbRank6 bitboard = 16711680
	bbRank7 bitboard = 65280
	bbRank8 bitboard = 255
)

func bbForSquare(sq Square) bitboard {
	return bitboard(1<<63) >> (uint(sq) & 63)
}

var (
	bbFiles = [8]bitboard{bbFileA, bbFileB, bbFileC, bbFileD, bbFileE, bbFileF, bbFileG, bbFileH}
	bbRanks = [8]bitboard{bbRank1, bbRank2, bbRank3, bbRank4, bbRank5, bbRank6, bbRank7, bbRank8}

	bbDiagonals = [64]bitboard{9241421688590303745, 4620710844295151872, 2310355422147575808, 1155177711073755136, 577588855528488960, 288794425616760832, 144396663052566528, 72057594037927936, 36099303471055874, 9241421688590303745, 4620710844295151872, 2310355422147575808, 1155177711073755136, 577588855528488960, 288794425616760832, 144396663052566528, 141012904183812, 36099303471055874, 9241421688590303745, 4620710844295151872, 2310355422147575808, 1155177711073755136, 577588855528488960, 288794425616760832, 550831656968, 141012904183812, 36099303471055874, 9241421688590303745, 4620710844295151872, 2310355422147575808, 1155177711073755136, 577588855528488960, 2151686160, 550831656968, 141012904183812, 36099303471055874, 9241421688590303745, 4620710844295151872, 2310355422147575808, 1155177711073755136, 8405024, 2151686160, 550831656968, 141012904183812, 36099303471055874, 9241421688590303745, 4620710844295151872, 2310355422147575808, 32832, 8405024, 2151686160, 550831656968, 141012904183812, 36099303471055874, 9241421688590303745, 4620710844295151872, 128, 32832, 8405024, 2151686160, 550831656968, 141012904183812, 36099303471055874, 9241421688590303745}

	bbAntiDiagonals = [64]bitboard{9223372036854775808, 4647714815446351872, 2323998145211531264, 1161999622361579520, 580999813328273408, 290499906672525312, 145249953336295424, 72624976668147840, 4647714815446351872, 2323998145211531264, 1161999622361579520, 580999813328273408, 290499906672525312, 145249953336295424, 72624976668147840, 283691315109952, 2323998145211531264, 1161999622361579520, 580999813328273408, 290499906672525312, 145249953336295424, 72624976668147840, 283691315109952, 1108169199648, 1161999622361579520, 580999813328273408, 290499906672525312, 145249953336295424, 72624976668147840, 283691315109952, 1108169199648, 4328785936, 580999813328273408, 290499906672525312, 145249953336295424, 72624976668147840, 283691315109952, 1108169199648, 4328785936, 16909320, 290499906672525312, 145249953336295424, 72624976668147840, 283691315109952, 1108169199648, 4328785936, 16909320, 66052, 145249953336295424, 72624976668147840, 283691315109952, 1108169199648, 4328785936, 16909320, 66052, 258, 72624976668147840, 283691315109952, 1108169199648, 4328785936, 16909320, 66052, 258, 1}

	bbKnightMoves = [64]bitboard{9077567998918656, 4679521487814656, 38368557762871296, 19184278881435648, 9592139440717824, 4796069720358912, 2257297371824128, 1128098930098176, 2305878468463689728, 1152939783987658752, 9799982666336960512, 4899991333168480256, 2449995666584240128, 1224997833292120064, 576469569871282176, 288234782788157440, 4620693356194824192, 11533718717099671552, 5802888705324613632, 2901444352662306816, 1450722176331153408, 725361088165576704, 362539804446949376, 145241105196122112, 18049583422636032, 45053588738670592, 22667534005174272, 11333767002587136, 5666883501293568, 2833441750646784, 1416171111120896, 567348067172352, 70506185244672, 175990581010432, 88545054707712, 44272527353856, 22136263676928, 11068131838464, 5531918402816, 2216203387392, 275414786112, 687463207072, 345879119952, 172939559976, 86469779988, 43234889994, 21609056261, 8657044482, 1075839008, 2685403152, 1351090312, 675545156, 337772578, 168886289, 84410376, 33816580, 4202496, 10489856, 5277696, 2638848, 1319424, 659712, 329728, 132096}

	bbBishopMoves = [64]bitboard{18049651735527937, 45053622886727936, 22667548931719168, 11334324221640704, 5667164249915392, 2833579985862656, 1416240237150208, 567382630219904, 4611756524879479810, 11529391036782871041, 5764696068147249408, 2882348036221108224, 1441174018118909952, 720587009051099136, 360293502378066048, 144117404414255168, 2323857683139004420, 1197958188344280066, 9822351133174399489, 4911175566595588352, 2455587783297826816, 1227793891648880768, 577868148797087808, 288793334762704928, 1161999073681608712, 581140276476643332, 326598935265674242, 9386671504487645697, 4693335752243822976, 2310639079102947392, 1155178802063085600, 577588851267340304, 580999811184992272, 290500455356698632, 145390965166737412, 108724279602332802, 9241705379636978241, 4620711952330133792, 2310355426409252880, 1155177711057110024, 290499906664153120, 145249955479592976, 72625527495610504, 424704217196612, 36100411639206946, 9241421692918565393, 4620710844311799048, 2310355422147510788, 145249953336262720, 72624976676520096, 283693466779728, 1659000848424, 141017232965652, 36099303487963146, 9241421688590368773, 4620710844295151618, 72624976668147712, 283691315142656, 1108177604608, 6480472064, 550848566272, 141012904249856, 36099303471056128, 9241421688590303744}

	bbRookMoves = [64]bitboard{9187484529235886208, 13781085504453754944, 16077885992062689312, 17226286235867156496, 17800486357769390088, 18087586418720506884, 18231136449196065282, 18302911464433844481, 9259260648297103488, 4665518383679160384, 2368647251370188832, 1220211685215703056, 645993902138460168, 358885010599838724, 215330564830528002, 143553341945872641, 9259541023762186368, 4629910699613634624, 2315095537539358752, 1157687956502220816, 578984165983651848, 289632270724367364, 144956323094725122, 72618349279904001, 9259542118978846848, 4629771607097753664, 2314886351157207072, 1157443723186933776, 578722409201797128, 289361752209228804, 144681423712944642, 72341259464802561, 9259542123257036928, 4629771063767613504, 2314885534022901792, 1157442769150545936, 578721386714368008, 289360695496279044, 144680349887234562, 72340177082712321, 9259542123273748608, 4629771061645230144, 2314885530830970912, 1157442765423841296, 578721382720276488, 289360691368494084, 144680345692602882, 72340172854657281, 9259542123273813888, 4629771061636939584, 2314885530818502432, 1157442765409283856, 578721382704674568, 289360691352369924, 144680345676217602, 72340172838141441, 9259542123273814143, 4629771061636907199, 2314885530818453727, 1157442765409226991, 578721382704613623, 289360691352306939, 144680345676153597, 72340172838076926}

	bbQueenMoves = [64]bitboard{9205534180971414145, 13826139127340482880, 16100553540994408480, 17237620560088797200, 17806153522019305480, 18090419998706369540, 18232552689433215490, 18303478847064064385, 13871017173176583298, 16194909420462031425, 8133343319517438240, 4102559721436811280, 2087167920257370120, 1079472019650937860, 575624067208594050, 287670746360127809, 11583398706901190788, 5827868887957914690, 12137446670713758241, 6068863523097809168, 3034571949281478664, 1517426162373248132, 722824471891812930, 361411684042608929, 10421541192660455560, 5210911883574396996, 2641485286422881314, 10544115227674579473, 5272058161445620104, 2600000831312176196, 1299860225776030242, 649930110732142865, 9840541934442029200, 4920271519124312136, 2460276499189639204, 1266167048752878738, 9820426766351346249, 4910072647826412836, 2455035776296487442, 1227517888139822345, 9550042029937901728, 4775021017124823120, 2387511058326581416, 1157867469641037908, 614821794359483434, 9530782384287059477, 4765391190004401930, 2382695595002168069, 9404792076610076608, 4702396038313459680, 2315169224285282160, 1157444424410132280, 578862399937640220, 325459994840333070, 9386102034266586375, 4693051017133293059, 9332167099941961855, 4630054752952049855, 2314886638996058335, 1157442771889699055, 578721933553179895, 289501704256556795, 180779649147209725, 9313761861428380670}

	bbKingMoves = [64]bitboard{4665729213955833856, 11592265440851656704, 5796132720425828352, 2898066360212914176, 1449033180106457088, 724516590053228544, 362258295026614272, 144959613005987840, 13853283560024178688, 16186183351374184448, 8093091675687092224, 4046545837843546112, 2023272918921773056, 1011636459460886528, 505818229730443264, 216739030602088448, 54114388906344448, 63227278716305408, 31613639358152704, 15806819679076352, 7903409839538176, 3951704919769088, 1975852459884544, 846636838289408, 211384331665408, 246981557485568, 123490778742784, 61745389371392, 30872694685696, 15436347342848, 7718173671424, 3307175149568, 825720045568, 964771708928, 482385854464, 241192927232, 120596463616, 60298231808, 30149115904, 12918652928, 3225468928, 3768639488, 1884319744, 942159872, 471079936, 235539968, 117769984, 50463488, 12599488, 14721248, 7360624, 3680312, 1840156, 920078, 460039, 197123, 49216, 57504, 28752, 14376, 7188, 3594, 1797, 770}
)

var (
	pawnAttacks [Black + 1][64]bitboard
	between     [64][64]bitboard
)

func init() {
	for sq := A1; sq <= H8; sq++ {
		bb := bbForSquare(sq)
		pawnAttacks[White][sq] = (bb&^bbFileH)>>9 | (bb&^bbFileA)>>7
		pawnAttacks[Black][sq] = (bb&^bbFileH)<<7 | (bb&^bbFileA)<<9
		for _, step := range [...]Square{-9, -8, -7, -1, 1, 7, 8, 9} {
			var path bitboard
			for to := sq + step; to >= A1 && to <= H8; to += step {
				df := to.File() - (to - step).File()
				if df < -1 || df > 1 {
					break
				}
				between[sq][to] = path
				path |= bbForSquare(to)
			}
		}
	}
}
