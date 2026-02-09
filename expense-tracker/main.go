package main

import ("bufio";"os";"strings")

func main() {
	rg := &Rg{h: make(map[string]H)}
	dp := &Dp{a: &Ja{p: &Fp{"expenses.json"}}}; dp.c = dp.a.Ld()
	ot := &Ot{s: &Os{p: &Sp{}}}

	rg.Ad("1", &Ch1{d: dp, o: ot}); rg.Ad("2", &Ch2{d: dp, o: ot})
	rg.Ad("3", &Ch3{d: dp, o: ot}); rg.Ad("4", &Ch4{d: dp, o: ot})

	sc := bufio.NewScanner(os.Stdin)
	for { ot.Mn(); sc.Scan(); k := strings.TrimSpace(sc.Text())
		if k == "0" { return }; rg.Ex(k, sc)
	}
}
