// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package fdt

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

// memReader gives access to a blob like memory that only supports aligned
// word accesses: reads beyond the blob return zero, the highest offset read is
// recorded, and an unaligned Read32 is reported.
type memReader struct {
	b          []byte
	maxOff     uint32
	unaligned  bool
	readBeyond bool
}

func (m *memReader) touch(off, n uint32) {
	if off+n > m.maxOff {
		m.maxOff = off + n
	}

	if int(off+n) > len(m.b) {
		m.readBeyond = true
	}
}

func (m *memReader) reader() Reader {
	return Reader{
		Read32: func(off uint32) uint32 {
			if off%4 != 0 {
				m.unaligned = true
				return 0
			}

			m.touch(off, 4)

			var w [4]byte
			copy(w[:], m.b[min(int(off), len(m.b)):])

			return binary.LittleEndian.Uint32(w[:])
		},
		Read8: func(off uint32) byte {
			m.touch(off, 1)

			if int(off) >= len(m.b) {
				return 0
			}

			return m.b[off]
		},
	}
}

type prop struct {
	name string
	val  []byte
}

type node struct {
	name  string
	props []prop
	kids  []node
}

// build serializes a tree as a version 17 blob.
func build(root node) []byte {
	var st, strs bytes.Buffer

	be := binary.BigEndian
	w32 := func(b *bytes.Buffer, v uint32) { _ = binary.Write(b, be, v) }
	pad := func(b *bytes.Buffer) {
		for b.Len()%4 != 0 {
			b.WriteByte(0)
		}
	}

	var emit func(n node)
	emit = func(n node) {
		w32(&st, tagBeginNode)
		st.WriteString(n.name)
		st.WriteByte(0)
		pad(&st)

		for _, p := range n.props {
			off := uint32(strs.Len())
			strs.WriteString(p.name)
			strs.WriteByte(0)

			w32(&st, tagProp)
			w32(&st, uint32(len(p.val)))
			w32(&st, off)
			st.Write(p.val)
			pad(&st)
		}

		for _, k := range n.kids {
			emit(k)
		}

		w32(&st, tagEndNode)
	}

	emit(root)
	w32(&st, tagEnd)

	offStruct := uint32(headerSize)
	offStrings := offStruct + uint32(st.Len())
	total := offStrings + uint32(strs.Len())

	var h bytes.Buffer
	for _, v := range []uint32{magic, total, offStruct, offStrings, offStruct, 17, 16, 0, uint32(strs.Len()), uint32(st.Len())} {
		w32(&h, v)
	}

	h.Write(st.Bytes())
	h.Write(strs.Bytes())

	return h.Bytes()
}

func seed32() []byte {
	s := make([]byte, 32)
	for i := range s {
		s[i] = byte(i + 1)
	}

	return s
}

func tree(chosenKids []node, chosenProps []prop) node {
	return node{
		name: "",
		kids: []node{
			{name: "memory@40000000", props: []prop{{"rng-seed", []byte{9, 9, 9, 9}}}},
			{name: "chosen", props: chosenProps, kids: chosenKids},
		},
	}
}

func TestRNGSeed(t *testing.T) {
	sub := node{name: "sub", props: []prop{{"rng-seed", bytes.Repeat([]byte{0xee}, 32)}}}

	for _, tc := range []struct {
		name string
		blob []byte
		ok   bool
		want []byte
	}{
		{"plain", build(tree(nil, []prop{{"rng-seed", seed32()}})), true, seed32()},
		{"after subnode", build(tree([]node{sub}, []prop{{"rng-seed", seed32()}})), true, seed32()},
		{"only in subnode", build(tree([]node{sub}, nil)), false, nil},
		{"short seed refused", build(tree(nil, []prop{{"rng-seed", seed32()[:16]}})), false, nil},
		{"longer seed ok", build(tree(nil, []prop{{"rng-seed", append(seed32(), 0xaa)}})), true, seed32()},
		{"not in memory node", build(node{kids: []node{{name: "memory", props: []prop{{"rng-seed", seed32()}}}}}), false, nil},
		{"empty", nil, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &memReader{b: tc.blob}
			buf := make([]byte, 32)

			if ok := RNGSeed(m.reader(), buf); ok != tc.ok {
				t.Fatalf("ok = %v, want %v", ok, tc.ok)
			}

			if tc.ok && !bytes.Equal(buf, tc.want) {
				t.Fatalf("seed %x, want %x", buf, tc.want)
			}

			if m.unaligned || (m.readBeyond && tc.blob != nil) {
				t.Fatalf("unaligned=%v readBeyond=%v", m.unaligned, m.readBeyond)
			}
		})
	}
}

func TestHeaderValidation(t *testing.T) {
	good := build(tree(nil, []prop{{"rng-seed", seed32()}}))

	set := func(off int, v uint32) []byte {
		b := append([]byte(nil), good...)
		binary.BigEndian.PutUint32(b[off:], v)
		return b
	}

	total := uint32(len(good))

	for name, blob := range map[string][]byte{
		"bad magic":          set(0, 0xdeadbeef),
		"odd offStruct":      set(8, 41),
		"offStruct past end": set(8, total+4),
		"odd sizeStruct":     set(36, 3),
		"sizeStruct huge":    set(36, total),
		"offStrings past":    set(12, total+1),
		"sizeStrings huge":   set(32, 0xffffffff),
		"totalsize huge":     set(4, 0xffffffff),
		"totalsize tiny":     set(4, 8),
		"old version":        set(20, 16),
		"truncated":          good[:total/2],
	} {
		t.Run(name, func(t *testing.T) {
			m := &memReader{b: blob}
			buf := make([]byte, 32)

			if RNGSeed(m.reader(), buf) {
				t.Fatal("blob accepted")
			}

			if m.unaligned {
				t.Fatal("unaligned word read")
			}
		})
	}
}

func TestQEMUVirtDTB(t *testing.T) {
	blob, err := os.ReadFile("testdata/virt.dtb")
	if err != nil {
		t.Fatal(err)
	}

	m := &memReader{b: blob}
	buf := make([]byte, 32)

	if !RNGSeed(m.reader(), buf) {
		t.Fatal("rng-seed not found in QEMU virt blob")
	}

	if m.unaligned || m.readBeyond {
		t.Fatalf("unaligned=%v readBeyond=%v", m.unaligned, m.readBeyond)
	}

	if bytes.Equal(buf, make([]byte, 32)) {
		t.Fatal("zero seed")
	}
}

func FuzzChosenProperty(f *testing.F) {
	f.Add(build(tree(nil, []prop{{"rng-seed", seed32()}})))
	f.Add(build(tree([]node{{name: "s"}}, []prop{{"rng-seed", seed32()}})))

	if blob, err := os.ReadFile("testdata/virt.dtb"); err == nil {
		f.Add(blob)
		f.Add(blob[:len(blob)/2])
		f.Add(blob[:100])

		odd := append([]byte(nil), blob...)
		odd[11] |= 1
		f.Add(odd)
	}

	f.Fuzz(func(t *testing.T, blob []byte) {
		m := &memReader{b: blob}
		buf := make([]byte, 32)

		n, found := ChosenProperty(m.reader(), "rng-seed", buf)

		if m.unaligned {
			t.Fatal("unaligned word read")
		}

		if found && n < 0 {
			t.Fatal("negative length")
		}

		// no read beyond the totalsize the blob declares
		if m.maxOff > 0 && len(blob) >= 8 {
			total := binary.BigEndian.Uint32(blob[4:])
			if m.maxOff > headerSize && m.maxOff > total {
				t.Fatalf("read up to %d beyond totalsize %d", m.maxOff, total)
			}
		}
	})
}
