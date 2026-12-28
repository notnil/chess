package uci

import (
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/notnil/chess"
)

func TestCmdGoWithoutBestMove(t *testing.T) {
	out, writer := io.Pipe()
	defer out.Close()
	go func() {
		defer writer.Close()
		io.Copy(writer, strings.NewReader("info depth 0 score mate 0 nodes 1\nbestmove (none)\n"))
	}()

	engine := &Engine{
		out: out,
		mu:  &sync.RWMutex{},
		results: SearchResults{
			BestMove: &chess.Move{},
			Ponder:   &chess.Move{},
		},
	}
	if err := (CmdGo{}).ProcessResponse(engine); err != nil {
		t.Fatal(err)
	}

	results := engine.SearchResults()
	if results.BestMove != nil || results.Ponder != nil {
		t.Errorf("moves = %v and %v, want nil", results.BestMove, results.Ponder)
	}
	if results.Info.Nodes != 1 {
		t.Errorf("nodes = %d, want 1 from the final info line", results.Info.Nodes)
	}
}
