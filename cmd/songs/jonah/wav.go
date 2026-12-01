package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

// cutLoop reads a WAV file of floats (as the renderer wrote it) that holds two rounds of a loop and a little more (`over` frames), and writes the loop: the
// second round, whose beginning has the tails of the first in it. The seam is made smooth: the first `over` frames are blended (from the real continuation of
// the end, which is what comes after the last frame of the loop, to the second round as it is), so the end flows into the beginning with no jump.
func cutLoop(src, dst string, n, over int) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return fmt.Errorf("%s is not a WAV file", src)
	}
	var fmtChunk, data []byte
	for i := 12; i+8 <= len(b); {
		id, size := string(b[i:i+4]), int(binary.LittleEndian.Uint32(b[i+4:i+8]))
		end := min(i+8+size, len(b))
		switch id {
		case "fmt ":
			fmtChunk = b[i+8 : end]
		case "data":
			data = b[i+8 : end]
		}
		i += 8 + size + size&1
	}
	if fmtChunk == nil || data == nil || len(fmtChunk) < 16 {
		return fmt.Errorf("%s: no format or no data", src)
	}
	ch, bits := int(binary.LittleEndian.Uint16(fmtChunk[2:4])), int(binary.LittleEndian.Uint16(fmtChunk[14:16]))
	if bits != 32 {
		return fmt.Errorf("%s: %d bits, floats of 32 bits are what the renderer writes", src, bits)
	}
	frame := ch * 4
	if (2*n+over)*frame > len(data) {
		return fmt.Errorf("%s has %d frames, %d are needed", src, len(data)/frame, 2*n+over)
	}
	cut := make([]byte, n*frame)
	copy(cut, data[n*frame:2*n*frame])
	for t := range over {
		wgt := float32(t) / float32(over) // from the continuation (0) to the second round (1)
		for c := range ch {
			a := math.Float32frombits(binary.LittleEndian.Uint32(data[((2*n+t)*ch+c)*4:])) // the continuation of the end
			s := math.Float32frombits(binary.LittleEndian.Uint32(data[((n+t)*ch+c)*4:]))   // the second round
			binary.LittleEndian.PutUint32(cut[(t*ch+c)*4:], math.Float32bits(a*(1-wgt)+s*wgt))
		}
	}
	// the loop as the file says it: a "smpl" chunk with one loop that goes forward for ever, from the first frame to the last (the engines that read it, a
	// sampler, a game engine, play the file round and round by themselves)
	sr := binary.LittleEndian.Uint32(fmtChunk[4:8])
	smpl := make([]byte, 0, 60)
	for _, v := range []uint32{0, 0, 1_000_000_000 / sr, 60, 0, 0, 0, 1, 0, 0, 0, 0, uint32(n - 1), 0, 0} {
		smpl = binary.LittleEndian.AppendUint32(smpl, v) // maker, product, the time of a frame in ns, the note, its fraction, smpte (2), loops, sampler data; the loop: id, type (forward), start, end, fraction, plays (0: for ever)
	}
	out := make([]byte, 0, 44+len(fmtChunk)+len(smpl)+8+len(cut))
	out = append(out, "RIFF"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(4+8+len(fmtChunk)+len(fmtChunk)&1+8+len(smpl)+8+len(cut)))
	out = append(out, "WAVE"...)
	out = append(out, "fmt "...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(fmtChunk)))
	out = append(out, fmtChunk...)
	if len(fmtChunk)&1 == 1 {
		out = append(out, 0)
	}
	out = append(out, "smpl"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(smpl)))
	out = append(out, smpl...)
	out = append(out, "data"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(cut)))
	out = append(out, cut...)
	return os.WriteFile(dst, out, 0o644)
}
