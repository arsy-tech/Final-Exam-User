package main

import "bufio"

type Ch2 struct{ d *Dp; o *Ot }
func (h *Ch2) Ex(_ *bufio.Scanner) { for _, e := range h.d.Ga() { h.o.Re(e) } }
