package main

import (
	"archive/zip"
	"bytes"
	"sort"
	"strings"
)

func collectArt(src string) []byte {
	f := open(src)
	defer f.Close()
	d := scan(f)
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	count := 0
	var names []string
	for n := range d.files {
		if (strings.HasPrefix(n, "event/cutin/") || strings.HasPrefix(n, "graphic2d/facility/") || strings.HasPrefix(n, "graphic2d/common/") || strings.HasPrefix(n, "tutorial/") || strings.HasPrefix(n, "graphic2d/map/")) && (strings.HasSuffix(n, ".ctpk") || strings.HasSuffix(n, ".tpc") || strings.HasSuffix(n, ".gtx")) && !strings.Contains(n, "..") && !strings.Contains(n, ":") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	total := 0
	for _, name := range names {
		if v, ok := d.files[name]; ok {
			total += v.total
			check(total <= 180*mb, "Coleta grande demais")
			w, e := z.Create(name)
			must(e)
			_, e = w.Write(v.read(f))
			must(e)
			count++
		}
	}
	must(z.Close())
	check(count > 0, "Nenhum gráfico encontrado.")
	return data.Bytes()
}
