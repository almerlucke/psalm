package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
)

// Audio is a sound in memory: its channels as floats, the sample rate, how the file was stored, and the smpl chunk (the loop points) when it has one
type Audio struct {
	Rate  int
	Ch    [][]float64
	Bits  int    // of the file it was read from (32 with Float is a 32 bit float file)
	Float bool   // the file held floats
	Smpl  []byte // the payload of the smpl chunk, nil without one
}

// Frames is the length of the sound in samples
func (a *Audio) Frames() int {
	if len(a.Ch) == 0 {
		return 0
	}
	return len(a.Ch[0])
}

// ReadWAV reads a WAV file: 8, 16, 24 and 32 bit integers, 32 and 64 bit floats, any number of channels
func ReadWAV(path string) (*Audio, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, fmt.Errorf("%s is not a WAV file", path)
	}
	var tag, channels, bits int
	var rate int
	var data []byte
	a := &Audio{}
	for i := 12; i+8 <= len(b); {
		id, size := string(b[i:i+4]), int(binary.LittleEndian.Uint32(b[i+4:i+8]))
		end := min(i+8+size, len(b))
		body := b[i+8 : end]
		switch id {
		case "fmt ":
			if len(body) < 16 {
				return nil, fmt.Errorf("%s: a short fmt chunk", path)
			}
			tag = int(binary.LittleEndian.Uint16(body[0:2]))
			channels = int(binary.LittleEndian.Uint16(body[2:4]))
			rate = int(binary.LittleEndian.Uint32(body[4:8]))
			bits = int(binary.LittleEndian.Uint16(body[14:16]))
			if tag == 0xFFFE && len(body) >= 26 { // extensible: the real format is the first two bytes of the sub format
				tag = int(binary.LittleEndian.Uint16(body[24:26]))
			}
		case "data":
			data = body
		case "smpl":
			a.Smpl = append([]byte(nil), body...)
		}
		i += 8 + size + size&1
	}
	if channels < 1 || data == nil || rate == 0 {
		return nil, fmt.Errorf("%s: no format or no data", path)
	}
	bytes := bits / 8
	if bytes == 0 || (tag != 1 && tag != 3) {
		return nil, fmt.Errorf("%s: format %d with %d bits is not supported (PCM and float files are)", path, tag, bits)
	}
	frames := len(data) / (bytes * channels)
	a.Rate, a.Bits, a.Float = rate, bits, tag == 3
	a.Ch = make([][]float64, channels)
	for c := range a.Ch {
		a.Ch[c] = make([]float64, frames)
	}
	for n := range frames {
		for c := range channels {
			p := data[(n*channels+c)*bytes:]
			var v float64
			switch {
			case tag == 3 && bits == 32:
				v = float64(math.Float32frombits(binary.LittleEndian.Uint32(p)))
			case tag == 3 && bits == 64:
				v = math.Float64frombits(binary.LittleEndian.Uint64(p))
			case bits == 8:
				v = (float64(p[0]) - 128) / 128
			case bits == 16:
				v = float64(int16(binary.LittleEndian.Uint16(p))) / 32768
			case bits == 24:
				x := int32(p[0]) | int32(p[1])<<8 | int32(int8(p[2]))<<16
				v = float64(x) / 8388608
			case bits == 32:
				v = float64(int32(binary.LittleEndian.Uint32(p))) / 2147483648
			default:
				return nil, fmt.Errorf("%s: %d bits is not supported", path, bits)
			}
			a.Ch[c][n] = v
		}
	}
	return a, nil
}

// WriteWAV writes the sound as 16 or 24 bit integers (bits 16, 24; dithered with a triangular noise of a step when dither is set) or as 32 bit floats (bits 32), with the smpl chunk
// the sound has
func WriteWAV(path string, a *Audio, bits int, dither bool, seed uint64) error {
	if bits != 16 && bits != 24 && bits != 32 {
		return fmt.Errorf("%d bits: 16, 24 or 32 (float)", bits)
	}
	ch, frames := len(a.Ch), a.Frames()
	bytes := bits / 8
	tag := 1
	if bits == 32 {
		tag = 3
	}
	data := make([]byte, frames*ch*bytes)
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	scale := math.Pow(2, float64(bits-1))
	for n := range frames {
		for c := range ch {
			v := a.Ch[c][n]
			p := data[(n*ch+c)*bytes:]
			if bits == 32 {
				binary.LittleEndian.PutUint32(p, math.Float32bits(float32(v)))
				continue
			}
			x := v * (scale - 1)
			if dither {
				x += rng.Float64() - rng.Float64()
			}
			q := int32(math.Max(-scale, math.Min(scale-1, math.Round(x))))
			if bits == 16 {
				binary.LittleEndian.PutUint16(p, uint16(int16(q)))
			} else {
				p[0], p[1], p[2] = byte(q), byte(q>>8), byte(q>>16)
			}
		}
	}
	fmtChunk := make([]byte, 16)
	binary.LittleEndian.PutUint16(fmtChunk[0:], uint16(tag))
	binary.LittleEndian.PutUint16(fmtChunk[2:], uint16(ch))
	binary.LittleEndian.PutUint32(fmtChunk[4:], uint32(a.Rate))
	binary.LittleEndian.PutUint32(fmtChunk[8:], uint32(a.Rate*ch*bytes))
	binary.LittleEndian.PutUint16(fmtChunk[12:], uint16(ch*bytes))
	binary.LittleEndian.PutUint16(fmtChunk[14:], uint16(bits))
	chunk := func(id string, body []byte) []byte {
		out := append([]byte(id), 0, 0, 0, 0)
		binary.LittleEndian.PutUint32(out[4:], uint32(len(body)))
		out = append(out, body...)
		if len(body)&1 == 1 {
			out = append(out, 0)
		}
		return out
	}
	body := []byte("WAVE")
	body = append(body, chunk("fmt ", fmtChunk)...)
	if a.Smpl != nil {
		body = append(body, chunk("smpl", a.Smpl)...)
	}
	body = append(body, chunk("data", data)...)
	out := append([]byte("RIFF"), 0, 0, 0, 0)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(body)))
	out = append(out, body...)
	return os.WriteFile(path, out, 0o644)
}

// loopSpan says where the (first) loop of the smpl chunk is, in samples
func loopSpan(a *Audio) (start, end int, ok bool) {
	if len(a.Smpl) < 36+24 || binary.LittleEndian.Uint32(a.Smpl[28:]) < 1 {
		return 0, 0, false
	}
	return int(binary.LittleEndian.Uint32(a.Smpl[36+8:])), int(binary.LittleEndian.Uint32(a.Smpl[36+12:])), true
}
