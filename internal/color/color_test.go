package color

import "testing"

func TestParseHexRoundTrip(t *testing.T) {
	cases := map[string]RGB{
		"#FFFFFF": {255, 255, 255},
		"ffc107":  {255, 193, 7},
		"#000000": {0, 0, 0},
	}
	for in, want := range cases {
		got, err := ParseHex(in)
		if err != nil {
			t.Fatalf("ParseHex(%q) error: %v", in, err)
		}
		if got != want {
			t.Errorf("ParseHex(%q) = %+v, want %+v", in, got, want)
		}
	}
	if (RGB{255, 193, 7}).Hex() != "#FFC107" {
		t.Errorf("Hex() = %q, want #FFC107", (RGB{255, 193, 7}).Hex())
	}
}

func TestParseHexErrors(t *testing.T) {
	for _, bad := range []string{"", "#fff", "xyzxyz", "#12345g"} {
		if _, err := ParseHex(bad); err == nil {
			t.Errorf("ParseHex(%q) expected error", bad)
		}
	}
}

func TestClampInt(t *testing.T) {
	if ClampInt(-5) != 0 || ClampInt(300) != 255 || ClampInt(128) != 128 {
		t.Error("ClampInt out of range")
	}
}
