package main

import ("bufio";"fmt";"strconv")

type Ch4 struct{ d *Dp; o *Ot }
func (h *Ch4) Ex(s *bufio.Scanner) {
	fmt.Print("ID: "); s.Scan(); i, _ := strconv.Atoi(s.Text())
	h.d.Dx(i - 1); h.o.Rm("Deleted.")
}
