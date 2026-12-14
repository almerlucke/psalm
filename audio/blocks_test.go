package audio

import "testing"

// every input sample reaches the callback once and in order, and every rendered one the device
func TestBlocks(t *testing.T) {
	const size = 1024
	for name, lengths := range map[string][]int{
		"same": {1024}, "double": {2048}, "smaller": {128}, "uneven": {333}, "larger": {1500},
		"changing": {1024, 2048, 512, 512, 1024, 333, 2048},
	} {
		var rendered, seen, gathered float32
		b := NewBlocks(size, func(in, out [][]float32) {
			if len(in[0]) != size || len(out[0]) != size {
				t.Fatalf("%s: a block of %d frames", name, len(out[0]))
			}
			for i := range out[0] {
				seen++
				if in[0][i] != seen {
					t.Fatalf("%s: input sample %g, expected %g", name, in[0][i], seen)
				}
				rendered++
				out[0][i] = rendered
			}
		}, nil)
		b.gather = func(from, at, n int) {
			if want := int(gathered) % size; at != want {
				t.Fatalf("%s: gathered at %d, expected %d", name, at, want)
			}
			gathered += float32(n)
		}
		var given, got float32
		silent := 0
		for i := 0; got < 8*size; i++ {
			frames := lengths[i%len(lengths)]
			in := [][]float32{make([]float32, frames), make([]float32, frames)}
			out := [][]float32{make([]float32, frames), make([]float32, frames)}
			for k := range in[0] {
				given++
				in[0][k] = given
			}
			b.Process(in, out)
			for _, x := range out[0] {
				switch {
				case x == 0: // silence, where the delay comes in
					silent++
				case x != got+1:
					t.Fatalf("%s: output sample %g after %g", name, x, got)
				default:
					got = x
				}
			}
		}
		if silent > size {
			t.Errorf("%s: %d frames of silence first", name, silent)
		}
		if (name == "same" || name == "double") && silent != 0 {
			t.Errorf("%s: delayed by %d frames", name, silent)
		}
	}
}

func TestBlocksAllocatesNothing(t *testing.T) {
	b := NewBlocks(1024, func(_, _ [][]float32) {}, nil)
	for _, frames := range []int{2048, 333} {
		in := [][]float32{make([]float32, frames), make([]float32, frames)}
		out := [][]float32{make([]float32, frames), make([]float32, frames)}
		if n := testing.AllocsPerRun(100, func() { b.Process(in, out) }); n != 0 {
			t.Errorf("%d frames: %g allocations", frames, n)
		}
	}
}

// after Reset nothing of before is heard or taken in
func TestBlocksReset(t *testing.T) {
	var got float32
	b := NewBlocks(8, func(in, out [][]float32) {
		for i := range out[0] {
			got = max(got, in[0][i])
			out[0][i] = 1
		}
	}, nil)
	buf := func(v float32) [][]float32 {
		x := [][]float32{make([]float32, 12), make([]float32, 12)}
		for i := range x[0] {
			x[0][i] = v
		}
		return x
	}
	b.Process(buf(5), buf(0))
	b.Reset()
	got = 0
	out := buf(0)
	b.Process(buf(1), out)
	for i, v := range out[0][:8] {
		if v != 0 {
			t.Fatalf("frame %d: %g from before the reset", i, v)
		}
	}
	if got != 1 {
		t.Fatalf("input %g taken in after the reset", got)
	}
}
