package brand

import "testing"

// The colour maths must give the same brand.css on every architecture
// (palette.go explains why). On arm64 this test fails if a change lets a
// multiply and an add fuse again.

// Each case is a mix whose exact answer lies halfway between two values,
// where a fused multiply-add rounds the other way.
func TestMixIsTheSameOnEveryArchitecture(t *testing.T) {
	cases := []struct {
		c, to rgb
		f     float64
		want  rgb
	}{
		{rgb{80, 80, 80}, white, 0.06, rgb{90, 90, 90}},
		{rgb{31, 43, 55}, rgb{6, 68, 130}, 0.06, rgb{29, 44, 59}},
		{rgb{17, 18, 42}, rgb{242, 93, 217}, 0.06, rgb{31, 23, 53}},
	}
	for _, k := range cases {
		if got := k.c.mix(k.to, k.f); got != k.want {
			t.Errorf("%v mixed into %v by %v is %v, want %v", k.c, k.to, k.f, got, k.want)
		}
	}
}
