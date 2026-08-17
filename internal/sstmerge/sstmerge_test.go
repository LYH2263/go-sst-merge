package sstmerge_test
import ("testing"; "github.com/LYH2263/go-sst-merge/internal/sstmerge")
func TestPickNewerSeq(t *testing.T) {
	old := sstmerge.Entry{Key: "k", Seq: 1}
	new := sstmerge.Entry{Key: "k", Seq: 5}
	got := sstmerge.Pick(old, new)
	if got.Seq != 5 { t.Fatalf("seq=%d", got.Seq) }
}
