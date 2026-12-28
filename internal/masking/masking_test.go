package masking

import (
	"strings"
	"testing"
)

func TestHostAndPortMasking(t *testing.T) {
	if got := Host("192.168.1.11"); got != "19********11" {
		t.Errorf("Host = %q", got)
	}
	if got := Port(8021); got != "8**1" {
		t.Errorf("Port = %q", got)
	}
	if got := Host(""); got != "" {
		t.Errorf("Host empty = %q", got)
	}
	if got := Host("10.0.0.9"); strings.Contains(got, "10.0.0.9") || !strings.HasPrefix(got, "10") {
		t.Errorf("Host pendek = %q", got)
	}
}

func TestEndpointMasking(t *testing.T) {
	got := Endpoint("http://192.168.1.11:8021/api/v1")
	if strings.Contains(got, "192.168.1.11") || strings.Contains(got, "8021") {
		t.Fatalf("masih bocor: %q", got)
	}
	if !strings.HasPrefix(got, "http://19") || !strings.HasSuffix(got, "v1") {
		t.Errorf("prefix/suffix = %q", got)
	}
}

func TestTextMasking(t *testing.T) {
	in := `dial tcp 192.168.1.11:8021: connect refused; url http://10.0.0.9:8000/health`
	out := Text(in)
	for _, leak := range []string{"192.168.1.11", "10.0.0.9", ":8021", ":8000"} {
		if strings.Contains(out, leak) {
			t.Errorf("masih bocor %q di %q", leak, out)
		}
	}
	if !strings.Contains(out, "19********11") {
		t.Errorf("host tidak di-mask: %q", out)
	}
}
