package pdf

import (
	"bytes"
	"os"
	"testing"
	"time"

	cfont "github.com/tdewolff/font"
	"github.com/tdewolff/test"
)

func TestRestoreHeadModified(t *testing.T) {
	// SFNT.Write stamps the current time into head.modified, so font programs
	// differed between runs a second apart; restoreHeadModified puts the source
	// font's date back and keeps the checksums valid.
	data, err := os.ReadFile("../../resources/DejaVuSerif.ttf")
	test.Error(t, err)
	sfnt, err := cfont.ParseSFNT(data, 0)
	test.Error(t, err)
	orig := sfnt.Tables["head"][28:36]

	a := sfnt.Write()
	time.Sleep(1100 * time.Millisecond)
	b := sfnt.Write()
	test.T(t, bytes.Equal(a, b), false, "Write differs a second apart (premise)")

	restoreHeadModified(a, orig)
	restoreHeadModified(b, orig)
	test.T(t, bytes.Equal(a, b), true, "identical after restoring the date")

	// OpenType checksums: the head table's directory checksum is the sum of the
	// table with checkSumAdjustment zeroed, and the whole font sums to 0xB1B0AFBA.
	be := func(b []byte) uint32 { return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]) }
	sum := func(b []byte) uint32 {
		var s uint32
		for i := 0; i < len(b); i += 4 {
			var w [4]byte
			copy(w[:], b[i:min(i+4, len(b))])
			s += be(w[:])
		}
		return s
	}
	n := int(a[4])<<8 | int(a[5])
	for i := 0; i < n; i++ {
		rec := 12 + 16*i
		if string(a[rec:rec+4]) != "head" {
			continue
		}
		off, length := int(be(a[rec+8:])), int(be(a[rec+12:]))
		head := append([]byte(nil), a[off:off+length]...)
		adj := be(head[8:12])
		copy(head[8:12], []byte{0, 0, 0, 0})
		test.T(t, be(a[rec+4:]), sum(head), "head table checksum")
		whole := append([]byte(nil), a...)
		copy(whole[off+8:off+12], []byte{0, 0, 0, 0})
		test.T(t, adj, 0xB1B0AFBA-sum(whole), "checkSumAdjustment")
	}

	back, err := cfont.ParseSFNT(a, 0)
	test.Error(t, err)
	test.T(t, back.Head.Modified.Equal(sfnt.Head.Modified), true, "source date kept")
}
