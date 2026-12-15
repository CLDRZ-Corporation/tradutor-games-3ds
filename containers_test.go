package main

import (
	"archive/zip"
	"bytes"
	"net/http/httptest"
	"os"
	"testing"
)

func TestFormats(t *testing.T) {
	for _, base := range []int{0, 0x4000, 0x2040} {
		dir := t.TempDir()
		b := make([]byte, base+0x3000)
		if base == 0x4000 {
			copy(b[256:], "NCSD")
			le.PutUint32(b[0x120:], 32)
		}
		if base == 0x2040 {
			le.PutUint32(b, 0x2020)
		}
		h := b[base:]
		copy(h[256:], "NCCH")
		le.PutUint64(h[0x118:], gameID)
		le.PutUint32(h[0x1b0:], 8)
		le.PutUint32(h[0x1b4:], 16)
		copy(h[4096:], "IVFC")
		le.PutUint32(h[4096+0x4c:], 12)
		m := h[8192:]
		le.PutUint32(m, 40)
		le.PutUint32(m[28:], 40)
		le.PutUint32(m[32:], 48)
		le.PutUint32(m[36:], 96)
		le.PutUint64(m[56:], 4)
		le.PutUint32(m[68:], 16)
		for i, c := range "data.cpk" {
			m[72+2*i] = byte(c)
		}
		copy(m[96:], "CPK ")
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		w, e := z.Create("folder/game.app")
		must(e)
		_, e = w.Write(b)
		must(e)
		must(z.Close())
		p := prepare(dir, saveInput(dir, "input", &buf), true)
		v, e := os.ReadFile(p)
		must(e)
		if string(v) != "CPK " {
			t.Fatal(base)
		}
	}
}
func TestLocal(t *testing.T) {
	for _, v := range []struct {
		path, origin string
		code         int
	}{{"/secret", "", 200}, {"/", "", 404}, {"/secret", "https://example.org", 404}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", v.path, nil)
		r.Header.Set("Origin", v.origin)
		site(r.Host, "/secret").ServeHTTP(w, r)
		if w.Code != v.code {
			t.Fatal(v)
		}
	}
}
