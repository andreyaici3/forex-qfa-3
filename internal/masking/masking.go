// Package masking menyembunyikan alamat IP, endpoint, dan port agar aman
// ditampilkan ke member (menyisakan awalan & akhiran, tengah di-mask).
package masking

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const maskChar = '*'

// Middle menjaga prefix dan suffix karakter, bagian tengah diganti '*'.
func Middle(s string, prefix, suffix int) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	n := len(r)
	if prefix < 0 {
		prefix = 0
	}
	if suffix < 0 {
		suffix = 0
	}
	if n <= 2 {
		return strings.Repeat(string(maskChar), n)
	}
	if prefix+suffix >= n {
		prefix, suffix = 1, 1
	}
	masked := n - prefix - suffix
	if masked < 1 {
		prefix, suffix = 1, 1
		masked = n - prefix - suffix
	}
	return string(r[:prefix]) + strings.Repeat(string(maskChar), masked) + string(r[n-suffix:])
}

// Host memasking hostname/IP: 2 karakter awal & 2 akhir terlihat.
func Host(host string) string { return Middle(strings.TrimSpace(host), 2, 2) }

// Port memasking port string: 1 digit awal & 1 digit akhir terlihat.
func PortString(port string) string { return Middle(strings.TrimSpace(port), 1, 1) }

// Port memasking port numerik.
func Port(port int) string {
	if port <= 0 {
		return ""
	}
	return PortString(strconv.Itoa(port))
}

// Path memasking path endpoint.
func Path(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	return Middle(p, 2, 2)
}

// Endpoint memasking URL endpoint (scheme://host:port/path?query).
func Endpoint(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return Middle(raw, 4, 2)
	}
	host := u.Hostname()
	var b strings.Builder
	b.WriteString(u.Scheme)
	b.WriteString("://")
	b.WriteString(Host(host))
	if port := u.Port(); port != "" {
		b.WriteString(":")
		b.WriteString(PortString(port))
	}
	if u.Path != "" && u.Path != "/" {
		b.WriteString(Path(u.Path))
	}
	if u.RawQuery != "" {
		b.WriteString("?")
		b.WriteString(Middle(u.RawQuery, 2, 2))
	}
	return b.String()
}

var (
	urlRe      = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
	hostPortRe = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}:\d{1,5}\b`)
	ipv4Re     = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
)

// Text memasking semua URL, IP:port, dan IPv4 yang muncul di teks bebas
// (mis. pesan error dari bridge).
func Text(s string) string {
	if s == "" {
		return s
	}
	s = urlRe.ReplaceAllStringFunc(s, Endpoint)
	s = hostPortRe.ReplaceAllStringFunc(s, func(m string) string {
		idx := strings.LastIndex(m, ":")
		if idx <= 0 {
			return Host(m)
		}
		return Host(m[:idx]) + ":" + PortString(m[idx+1:])
	})
	s = ipv4Re.ReplaceAllStringFunc(s, Host)
	return s
}
