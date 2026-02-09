package main

import "bufio"

type H interface{ Ex(*bufio.Scanner) }

type Rg struct{ h map[string]H }
func (r *Rg) Ad(k string, v H) { r.h[k] = v }
func (r *Rg) Ex(k string, s *bufio.Scanner) { if v, ok := r.h[k]; ok { v.Ex(s) } }
