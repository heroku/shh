package shh

import (
	"testing"
)

func linesChannel(lines ...string) <-chan string {
	c := make(chan string, len(lines))
	for _, line := range lines {
		c <- line
	}
	close(c)
	return c
}

func TestParseOomKillCount_Present(t *testing.T) {
	count, found := parseOomKillCount(linesChannel(
		"nr_free_pages 123456",
		"oom_kill 7",
		"oom_kill_extra 99",
	))

	if !found {
		t.Fatalf("expected oom_kill to be found")
	}
	if count != 7 {
		t.Errorf("expected count=7, got=%d", count)
	}
}

func TestParseOomKillCount_Missing(t *testing.T) {
	_, found := parseOomKillCount(linesChannel(
		"nr_free_pages 123456",
		"pgmajfault 42",
	))

	if found {
		t.Errorf("expected oom_kill not to be found on kernels without it")
	}
}
