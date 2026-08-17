package sstmerge
type Entry struct { Key string; Seq uint64 }
func Pick(a, b Entry) Entry { if a.Seq <= b.Seq { return a }; return b }
