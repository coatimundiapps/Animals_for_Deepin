package cursor

import (
	"catcursor/internal/cat"
	"encoding/binary"
	"testing"
)

func TestXcursorFiles(t *testing.T) {
	u32 := func(b []byte) int { return int(binary.LittleEndian.Uint32(b)) }
	for _, coat := range []cat.Coat{cat.Black, cat.Ginger} {
		theme := Xcursor(coat)
		if string(theme[:4]) != "Xcur" || u32(theme[12:]) != len(linuxSizes)*Frames {
			t.Fatal("invalid Xcursor header")
		}
		for i := 0; i < u32(theme[12:]); i++ {
			toc := theme[16+i*12:]
			if u32(toc) != 0xfffd0002 {
				t.Fatal("wrong chunk type")
			}
			ch := theme[u32(toc[8:]):]
			n := u32(ch[16:])
			hot := Hotspot(n)
			if u32(ch[8:]) != linuxSizes[i/Frames] || u32(ch[20:]) != n || u32(ch[24:]) != hot.X || u32(ch[28:]) != hot.Y || u32(ch[32:]) != 117 {
				t.Fatalf("incorrect Xcursor entry %d", i)
			}
		}
	}
}
