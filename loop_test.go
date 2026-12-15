package psalm

import "testing"

func ringsOf(m *Module) int { return len(m.feedback) }

// a loop broken by taking a connection away does not leave rings that are filled for nothing, and
// made again it works as at first
func TestBrokenLoopDropsItsRings(t *testing.T) {
	a, b := newTest(1, 1, 0.1), newTest(1, 1, 0.1)
	a.Connect(0, b, 0)
	b.Connect(0, a, 0) // the loop a -> b -> a
	if ringsOf(a.Module)+ringsOf(b.Module) == 0 {
		t.Fatal("no rings when the loop is made")
	}
	if !a.Disconnect(0, b, 0) {
		t.Fatal("not disconnected")
	}
	if n := ringsOf(a.Module) + ringsOf(b.Module); n != 0 {
		t.Fatalf("%d rings left after the loop was broken", n)
	}
	for _, c := range b.Output(0).Connections {
		if c.ring != nil {
			t.Fatal("a connection of the broken loop keeps its ring")
		}
	}
	a.Connect(0, b, 0) // again
	if ringsOf(a.Module)+ringsOf(b.Module) == 0 {
		t.Fatal("no rings when the loop is made again")
	}
}

// a connection that is in another loop as well keeps its ring
func TestBrokenLoopKeepsRingsOfAnother(t *testing.T) {
	a, b, c := newTest(1, 1, 0.1), newTest(1, 1, 0.1), newTest(1, 1, 0.1)
	a.Connect(0, b, 0)
	b.Connect(0, a, 0) // a <-> b
	b.Connect(0, c, 0)
	c.Connect(0, b, 0) // b <-> c
	before := ringsOf(a.Module) + ringsOf(b.Module) + ringsOf(c.Module)
	if !b.Disconnect(0, c, 0) {
		t.Fatal("not disconnected")
	}
	// c -> b is not a loop any more; a <-> b still is
	if n := ringsOf(c.Module); n != 0 {
		t.Errorf("c is read in a loop no more, %d rings", n)
	}
	if n := ringsOf(a.Module) + ringsOf(b.Module); n == 0 {
		t.Errorf("the loop a <-> b lost its rings (%d of %d left)", n, before)
	}
}
