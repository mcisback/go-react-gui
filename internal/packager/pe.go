package packager

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"slices"
	"unicode/utf16"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

// Types of resources in Windows programs.
const (
	typeIcon      = 3
	typeGroupIcon = 14
	typeVersion   = 16
)

// resource is an entry of the resource section. Language 0x409 is English, the usual one for
// resources that do not depend on it.
type resource struct {
	kind, id uint32
	data     []byte
}

var le = binary.LittleEndian

// resources returns the icon and the description of a program.
func resources(icons []*image.NRGBA, version [4]uint16, texts map[string]string) []resource {
	var out []resource
	group := le.AppendUint16(le.AppendUint16(le.AppendUint16(nil, 0), 1), uint16(len(icons)))
	for i, img := range icons {
		data, id := appicon.Resource(img), uint32(i+1)
		out = append(out, resource{typeIcon, id, data})
		side := byte(img.Rect.Dx()) // 0 means 256
		group = append(group, side, side, 0, 0)
		group = le.AppendUint16(group, 1)
		group = le.AppendUint16(group, 32)
		group = le.AppendUint32(group, uint32(len(data)))
		group = le.AppendUint16(group, uint16(id))
	}
	return append(out, resource{typeGroupIcon, 1, group}, resource{typeVersion, 1, versionInfo(version, texts)})
}

// versionInfo encodes VS_VERSIONINFO, which the Explorer and the task manager show.
func versionInfo(version [4]uint16, texts map[string]string) []byte {
	wide := func(s string) []byte {
		var b []byte
		for _, u := range utf16.Encode([]rune(s + "\x00")) {
			b = le.AppendUint16(b, u)
		}
		return b
	}
	pad := func(b []byte) []byte {
		for len(b)%4 != 0 {
			b = append(b, 0)
		}
		return b
	}
	// Every block has its length, the length and the type of its value, a key, the value and
	// further blocks. Lengths of texts count characters.
	block := func(key string, text bool, value []byte, children ...[]byte) []byte {
		length, kind := len(value), uint16(0)
		if text {
			length, kind = len(value)/2, 1
		}
		b := le.AppendUint16(le.AppendUint16(le.AppendUint16(nil, 0), uint16(length)), kind)
		b = pad(append(b, wide(key)...))
		b = append(b, value...)
		for _, c := range children {
			b = append(pad(b), c...)
		}
		le.PutUint16(b, uint16(len(b)))
		return b
	}
	high, low := uint32(version[0])<<16|uint32(version[1]), uint32(version[2])<<16|uint32(version[3])
	var fixed []byte
	for _, v := range []uint32{0xfeef04bd, 0x10000, high, low, high, low, 0x3f, 0, 0x40004, 1, 0, 0, 0} {
		fixed = le.AppendUint32(fixed, v)
	}
	var keys []string
	for k := range texts {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var strings [][]byte
	for _, k := range keys {
		strings = append(strings, block(k, true, wide(texts[k])))
	}
	return block("VS_VERSION_INFO", false, fixed,
		block("StringFileInfo", true, nil, block("040904b0", true, nil, strings...)),
		block("VarFileInfo", true, nil, block("Translation", false, []byte{0x09, 0x04, 0xb0, 0x04})))
}

// section encodes the resources for the given address in memory. They must be sorted by type
// and number. The section consists of folders for the types, the numbers and the languages,
// then descriptions of the data, then the data.
func section(address uint32, all []resource) []byte {
	const folder, entry, description = 16, 8, 16
	var kinds [][]resource
	for _, r := range all {
		if n := len(kinds); n > 0 && kinds[n-1][0].kind == r.kind {
			kinds[n-1] = append(kinds[n-1], r)
		} else {
			kinds = append(kinds, []resource{r})
		}
	}
	numbers := folder + entry*len(kinds)
	languages := numbers + folder*len(kinds) + entry*len(all)
	descriptions := languages + (folder+entry)*len(all)
	position := descriptions + description*len(all)

	var b, folders2, folders3, infos, data bytes.Buffer
	head := func(w *bytes.Buffer, entries int) {
		binary.Write(w, le, []uint16{0, 0, 0, 0, 0, 0, 0, uint16(entries)})
	}
	const below = 1 << 31 // the entry leads to another folder
	head(&b, len(kinds))
	n := 0
	for _, kind := range kinds {
		binary.Write(&b, le, []uint32{kind[0].kind, uint32(numbers+folders2.Len()) | below})
		head(&folders2, len(kind))
		for _, r := range kind {
			binary.Write(&folders2, le, []uint32{r.id, uint32(languages+n*(folder+entry)) | below})
			head(&folders3, 1)
			binary.Write(&folders3, le, []uint32{0x409, uint32(descriptions + n*description)})
			for (position+data.Len())%8 != 0 {
				data.WriteByte(0)
			}
			binary.Write(&infos, le, []uint32{address + uint32(position+data.Len()), uint32(len(r.data)), 0, 0})
			data.Write(r.data)
			n++
		}
	}
	return slices.Concat(b.Bytes(), folders2.Bytes(), folders3.Bytes(), infos.Bytes(), data.Bytes())
}

// addResources adds a section with resources to a Windows program. This way, no files have to be put next to the source, where go build would look for them.
func addResources(program []byte, all []resource) ([]byte, error) {
	invalid := errors.New("the program has an unexpected format")
	if len(program) < 0x40 || string(program[:2]) != "MZ" {
		return nil, invalid
	}
	header := int(le.Uint32(program[0x3c:]))
	if header < 0 || header+24+224 > len(program) || string(program[header:header+4]) != "PE\x00\x00" {
		return nil, invalid
	}
	coff := header + 4
	optional := coff + 20
	count, optionalSize := int(le.Uint16(program[coff+2:])), int(le.Uint16(program[coff+16:]))
	// The table of directories begins later in programs for 64-bit processors.
	directories := map[uint16]int{0x10b: 96, 0x20b: 112}[le.Uint16(program[optional:])]
	if directories == 0 || optionalSize < directories+16*8 || optional+optionalSize > len(program) {
		return nil, invalid
	}
	directory := func(i int) int { return optional + directories + 8*i }
	const resourceDirectory, signatureDirectory = 2, 4
	if le.Uint32(program[directory(resourceDirectory):]) != 0 {
		return nil, errors.New("the program contains resources already, probably from a .syso file in the package; remove it and use -icon")
	}
	if le.Uint32(program[directory(signatureDirectory):]) != 0 {
		return nil, errors.New("the program is signed already")
	}
	memory, disk := le.Uint32(program[optional+32:]), le.Uint32(program[optional+36:])
	imageSize, headersSize := le.Uint32(program[optional+56:]), int(le.Uint32(program[optional+60:]))
	entry := optional + optionalSize + 40*count
	if memory == 0 || disk == 0 || entry+40 > headersSize || headersSize > len(program) || slices.Max(program[entry:entry+40]) != 0 {
		return nil, errors.New("the program has no room for another section")
	}
	align := func(n, to uint32) uint32 { return (n + to - 1) / to * to }
	address := align(imageSize, memory)
	content := section(address, all)

	out := slices.Clone(program)
	out = append(out, make([]byte, align(uint32(len(out)), disk)-uint32(len(out)))...)
	start := uint32(len(out))
	out = append(out, content...)
	out = append(out, make([]byte, align(uint32(len(out)), disk)-uint32(len(out)))...)

	copy(out[entry:], ".rsrc")
	for i, v := range []uint32{uint32(len(content)), address, uint32(len(out)) - start, start, 0, 0, 0, 0x40000040} { // readable data
		le.PutUint32(out[entry+8+4*i:], v)
	}
	le.PutUint16(out[coff+2:], uint16(count+1))
	le.PutUint32(out[optional+8:], le.Uint32(out[optional+8:])+uint32(len(out))-start) // SizeOfInitializedData
	le.PutUint32(out[optional+56:], align(address+uint32(len(content)), memory))
	le.PutUint32(out[optional+64:], 0) // the checksum is only used for drivers
	le.PutUint32(out[directory(resourceDirectory):], address)
	le.PutUint32(out[directory(resourceDirectory)+4:], uint32(len(content)))
	return out, nil
}
