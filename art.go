package main

import (
	"archive/zip"
	"bytes"
)

func collectArt(src string) []byte {
	f := open(src)
	defer f.Close()
	d := scan(f)
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	count := 0
	for _, name := range []string{"facility/pack/shop.arc", "facility/pack/top.arc", "facility/shop.spr3", "graphic2d/facility/shop/fclshop.gtx", "graphic2d/facility/shop/fclshop.tpc", "tutorial/t012.ctpk", "graphic2d/map/map.gtx", "graphic2d/map/map.tpc"} {
		if v, ok := d.files[name]; ok {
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
