package main

import ("bufio";"fmt")

type Ch1 struct{ d *Dp; o *Ot }
func (h *Ch1) Ex(s *bufio.Scanner) {
	fmt.Print("Name: "); s.Scan(); n := s.Text()
	fmt.Print("Amount: "); s.Scan(); v := s.Text()
	e := Nb().Wi(h.d.Nx()).Wn(n).Wv(v).Bld(); h.d.Ax(e)
	h.o.Rm(fmt.Sprintf("Added '%s' (ID:%d)", n, e.I))
}
