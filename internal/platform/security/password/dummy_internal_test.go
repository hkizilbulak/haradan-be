package password

import "testing"

func TestDummyHashUsesHasherParamsAndNeverMatches(t *testing.T) {
	h, err := NewHasher(TestParams())
	if err != nil {
		t.Fatal(err)
	}
	dummy := DummyHash(h)
	p, _, digest, err := decodeHash(dummy)
	if err != nil {
		t.Fatalf("dummy hash must decode: %v", err)
	}
	want := TestParams()
	if p != want || len(digest) != int(want.KeyLen) {
		t.Fatalf("dummy params = %+v, want %+v", p, want)
	}
	if ok, err := h.Verify(dummy, "timing-equalization-dummy-password"); err != nil || ok {
		t.Fatalf("dummy must never verify: ok=%v err=%v", ok, err)
	}
}
