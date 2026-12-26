package chess

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Scanner is modeled on the bufio.Scanner type but
// instead of reading lines, it reads chess games
// from concatenated PGN files.  It is designed to
// replace GamesFromPGN in order to handle very large
// PGN database files such as https://database.lichess.org/.
type Scanner struct {
	scanr *bufio.Scanner
	game  *Game
	err   error
}

// NewScanner returns a new scanner.
func NewScanner(r io.Reader) *Scanner {
	scanr := bufio.NewScanner(r)
	return &Scanner{scanr: scanr}
}

type scanState int

const (
	notInPGN scanState = iota
	inTagPairs
	inMoves
)

// Scan returns false if there was an error parsing
// a game or EOF was reached.  Running scan populates
// data for Next() and Err().
func (s *Scanner) Scan() bool {
	if s.err == io.EOF {
		return false
	}
	s.err = nil
	var sb strings.Builder
	state := notInPGN
	setGame := func() bool {
		game, err := decodePGN(sb.String())
		if err != nil {
			s.err = err
			return false
		}
		s.game = game
		return true
	}
	for {
		scan := s.scanr.Scan()
		if !scan {
			s.err = s.scanr.Err()
			// err is nil if io.EOF
			if s.err == nil {
				s.err = io.EOF
			}
			return setGame()
		}
		line := strings.TrimSpace(s.scanr.Text())
		isTagPair := strings.HasPrefix(line, "[")
		isMoveSeq := moveListRe.MatchString(line)
		switch state {
		case notInPGN:
			if !isTagPair {
				break
			}
			state = inTagPairs
			sb.WriteString(line + "\n")
		case inTagPairs:
			if isMoveSeq {
				state = inMoves
			}
			sb.WriteString(line + "\n")
		case inMoves:
			if line == "" {
				return setGame()
			}
			sb.WriteString(line + "\n")
		}
	}
}

// Next returns the game from the most recent Scan.
func (s *Scanner) Next() *Game {
	return s.game
}

// Err returns an error encountered during scanning.
// Typically this will be a PGN parsing error or an
// io.EOF.
func (s *Scanner) Err() error {
	return s.err
}

// GamesFromPGN returns all PGN decoding games from the
// reader.  It is designed to be used decoding multiple PGNs
// in the same file.  An error is returned if there is an
// issue parsing the PGNs.
// Deprecated: Use Scanner instead.
func GamesFromPGN(r io.Reader) ([]*Game, error) {
	games := []*Game{}
	current := ""
	count := 0
	totalCount := 0
	br := bufio.NewReader(r)
	eof := false
	for !eof {
		line, err := br.ReadString('\n')
		if err == io.EOF {
			eof = true
		} else if err != nil {
			return nil, err
		}
		if strings.TrimSpace(line) == "" {
			count++
		} else {
			current += line
		}
		if count == 2 || eof {
			game, err := decodePGN(current)
			if err != nil {
				return nil, err
			}
			games = append(games, game)
			count = 0
			current = ""
			totalCount++
		}
	}
	return games, nil
}

type multiDecoder []Decoder

func (a multiDecoder) Decode(pos *Position, s string) (*Move, error) {
	for _, d := range a {
		m, err := d.Decode(pos, s)
		if err == nil {
			return m, nil
		}
	}
	return nil, fmt.Errorf(`chess: failed to decode notation text "%s" for position %s`, s, pos)
}

func decodePGN(pgn string) (*Game, error) {
	tagPairs := getTagPairs(pgn)
	moveComments, outcome, err := moveListWithComments(pgn)
	if err != nil {
		return nil, err
	}

	gameFuncs := []func(*Game){}
	for _, tp := range tagPairs {
		if strings.ToLower(tp.Key) == "fen" {
			fenFunc, err := FEN(tp.Value)
			if err != nil {
				return nil, fmt.Errorf("chess: pgn decode error %s on tag %s", err.Error(), tp.Key)
			}
			gameFuncs = append(gameFuncs, fenFunc)
			break
		}
	}
	gameFuncs = append(gameFuncs, TagPairs(tagPairs))
	g := NewGame(gameFuncs...)
	g.ignoreAutomaticDraws = true
	if n := len(moveComments); n > 0 {
		g.moves = make([]*Move, 0, n)
		g.comments = make([][]string, 0, n)
		g.positions = make([]*Position, 1, n+1)
		g.positions[0] = g.pos
	}
	decoder := multiDecoder([]Decoder{AlgebraicNotation{}, LongAlgebraicNotation{}, UCINotation{}})
	for _, move := range moveComments {
		m, err := decoder.Decode(g.Position(), move.MoveStr)
		if err != nil {
			return nil, fmt.Errorf("chess: pgn decode error %s on move %d", err.Error(), g.Position().fullMoveCount())
		}
		if err := g.Move(m); err != nil {
			return nil, fmt.Errorf("chess: pgn invalid move error %s on move %d", err.Error(), g.Position().fullMoveCount())
		}
		g.comments[len(g.comments)-1] = move.Comments
	}
	g.outcome = outcome

	return g, nil
}

func encodePGN(g *Game) string {
	var s strings.Builder
	s.Grow(len(g.tagPairs)*32 + len(g.moves)*8 + 4)
	for _, tag := range g.tagPairs {
		s.WriteByte('[')
		s.WriteString(tag.Key)
		s.WriteString(" \"")
		s.WriteString(tag.Value)
		s.WriteString("\"]\n")
	}
	s.WriteByte('\n')
	for i, move := range g.moves {
		txt := g.notation.Encode(g.positions[i], move)
		if i%2 == 0 {
			s.WriteString(strconv.Itoa(i/2 + 1))
			s.WriteString(". ")
			s.WriteString(txt)
		} else {
			s.WriteByte(' ')
			s.WriteString(txt)
			s.WriteByte(' ')
		}
		if len(g.comments) > i {
			for _, c := range g.comments[i] {
				s.WriteString(" { ")
				s.WriteString(c)
				s.WriteString(" } ")
			}
		}
	}
	s.WriteByte(' ')
	s.WriteString(string(g.outcome))
	return s.String()
}

var (
	moveListRe   = regexp.MustCompile(`^\d+\.`)
	tagPairRegex = regexp.MustCompile(`\[(.*)\s\"(.*)\"\]`)
)

func getTagPairs(pgn string) []*TagPair {
	matches := tagPairRegex.FindAllStringSubmatch(pgn, -1)
	tagPairs := make([]*TagPair, len(matches))
	for i, m := range matches {
		tagPairs[i] = &TagPair{Key: m[1], Value: m[2]}
	}
	return tagPairs
}

type moveWithComment struct {
	MoveStr  string
	Comments []string
}

var moveListTokenRe = regexp.MustCompile(`(?:\d+\.)|(O-O(?:-O)?|\w*[abcdefgh][12345678]\w*(?:=[QRBN])?(?:\+|#)?)|(?:\{([^}]*)\})|(?:\([^)]*\))|(\*|0-1|1-0|1\/2-1\/2)`)

func moveListWithComments(pgn string) ([]moveWithComment, Outcome, error) {
	pgn = stripTagPairs(pgn)
	if !strings.ContainsAny(pgn, "{}()") {
		if moves, outcome, ok := plainMoves(pgn); ok {
			return moves, outcome, nil
		}
	}
	return parseMoveText(pgn)
}

// plainMoves handles whitespace-separated main lines. Fall back to the full
// tokenizer for annotations, attached move numbers and less common syntax.
func plainMoves(pgn string) ([]moveWithComment, Outcome, bool) {
	fields := strings.Fields(pgn)
	moves := make([]moveWithComment, 0, len(fields))
	for _, token := range fields {
		switch token {
		case "*", "1-0", "0-1", "1/2-1/2":
			return moves, Outcome(token), true
		case "O-O", "O-O-O":
		default:
			if strings.HasSuffix(token, ".") && len(token) > 1 {
				for i := 0; i < len(token)-1; i++ {
					if token[i] < '0' || token[i] > '9' {
						return nil, "", false
					}
				}
				continue
			}
			// The general tokenizer accepts a word ending in a square
			// followed by an optional check or mate suffix.
			end := len(token)
			if token[end-1] == '+' || token[end-1] == '#' {
				end--
			}
			if end < 2 {
				return nil, "", false
			}
			if _, ok := parseSquare(token[end-2 : end]); !ok {
				return nil, "", false
			}
			for i := 0; i < end-2; i++ {
				c := token[i]
				if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
					return nil, "", false
				}
			}
		}
		moves = append(moves, moveWithComment{MoveStr: token})
	}
	return moves, "", true
}

func parseMoveText(pgn string) ([]moveWithComment, Outcome, error) {
	var outcome Outcome
	moves := []moveWithComment{}
	// moveListTokenRe doesn't work w/ nested variations
	pgn, err := stripVariations(pgn)
	if err != nil {
		return moves, outcome, err
	}

	for _, match := range moveListTokenRe.FindAllStringSubmatch(pgn, -1) {
		move, commentText, outcomeText := match[1], match[2], match[3]
		if len(move+commentText+outcomeText) == 0 {
			continue
		}

		if outcomeText != "" {
			outcome = Outcome(outcomeText)
			break
		}

		if commentText != "" {
			moves[len(moves)-1].Comments = append(moves[len(moves)-1].Comments, strings.TrimSpace(commentText))
		}

		if move != "" {
			moves = append(moves, moveWithComment{MoveStr: move})
		}
	}
	return moves, outcome, nil
}

func stripTagPairs(pgn string) string {
	lines := strings.Split(pgn, "\n")
	cp := []string{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "[") {
			cp = append(cp, line)
		}
	}
	return strings.Join(cp, "\n")
}

func stripVariations(pgn string) (string, error) {
	var ret strings.Builder

	variationDepth := 0
	inCommentSection := false

	for _, c := range pgn {
		if c == '{' {
			if inCommentSection {
				return "", fmt.Errorf("chess: pgn decode mismatched { in variation: %v", pgn)
			}
			inCommentSection = true
		} else if c == '}' {
			if !inCommentSection {
				return "", fmt.Errorf("chess: pgn decode mismatched } in variation: %v", pgn)
			}
			inCommentSection = false
		}
		if !inCommentSection && c == '(' {
			variationDepth++
			continue
		}
		if !inCommentSection && c == ')' {
			if variationDepth <= 0 {
				return "", fmt.Errorf("chess: pgn decode mismatched parenthesis in variation: %v", pgn)
			}
			variationDepth--
			continue
		}
		if variationDepth == 0 {
			_, err := ret.WriteRune(c)
			if err != nil {
				return "", err
			}
		}
	}

	return ret.String(), nil
}
