package main

import ("bufio";"fmt";"strconv")

type Ch3 struct{ d *Dp; o *Ot }
func (h *Ch3) Ex(s *bufio.Scanner) {
	fmt.Print("ID: "); s.Scan(); i, _ := strconv.Atoi(s.Text())
	fmt.Print("New name: "); s.Scan(); n := s.Text()
	fmt.Print("New amount: "); s.Scan(); v := s.Text()
	h.d.Ux(i-1, Nb().Wi(i).Wn(n).Wv(v).Bld()); h.o.Rm("Updated.")
}
