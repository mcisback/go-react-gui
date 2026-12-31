package packager

import (
	"encoding/binary"
	"errors"
)

// join makes a universal program from programs for different processors. macOS starts the right
// one. Each of them keeps its signature.
func join(programs [][]byte) ([]byte, error) {
	const align = 14 // 16 kB, the size of a page on Apple silicon
	be := binary.BigEndian
	head := be.AppendUint32(be.AppendUint32(nil, 0xcafebabe), uint32(len(programs)))
	offset := uint32(1) << align
	var body []byte
	for _, p := range programs {
		if len(p) < 32 || binary.LittleEndian.Uint32(p) != 0xfeedfacf {
			return nil, errors.New("this is not a program for a 64-bit Mac")
		}
		for uint32(len(body))%(1<<align) != 0 {
			body = append(body, 0)
		}
		// The processor, its variant, and where the program is.
		for _, v := range []uint32{binary.LittleEndian.Uint32(p[4:]), binary.LittleEndian.Uint32(p[8:]), offset + uint32(len(body)), uint32(len(p)), align} {
			head = be.AppendUint32(head, v)
		}
		body = append(body, p...)
	}
	out := make([]byte, offset, int(offset)+len(body))
	copy(out, head)
	return append(out, body...), nil
}
