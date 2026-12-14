package screen

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"
)

// Busca longa não trava a saída do programa: Write segue entre os blocos.
func TestSearchDoesNotBlockWrites(t *testing.T) {
	s := New(120, 5, Options{Scrollback: 300_000})
	for i := range 300_000 {
		fmt.Fprintf(s, "linha %d com algum texto para a busca ler inteira\r\n", i)
	}
	done := make(chan time.Duration)
	go func() {
		t0 := time.Now()
		s.Search(regexp.MustCompile("nada-casa-isso"))
		done <- time.Since(t0)
	}()
	time.Sleep(20 * time.Millisecond)
	t0 := time.Now()
	s.Write([]byte("eco\r\n"))
	write := time.Since(t0)
	total := <-done
	if total < 100*time.Millisecond {
		t.Skipf("busca rápida demais para medir (%v)", total)
	}
	if write > total/3 {
		t.Fatalf("Write esperou %v de uma busca de %v", write, total)
	}
}

func TestSearchCancel(t *testing.T) {
	s := New(120, 5, Options{Scrollback: 300_000})
	for i := range 300_000 {
		fmt.Fprintf(s, "linha %d\r\n", i)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.SearchCtx(ctx, regexp.MustCompile("linha")); err == nil {
		t.Fatal("esperava cancelamento")
	}
}
