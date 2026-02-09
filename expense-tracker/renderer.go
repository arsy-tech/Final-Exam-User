package main

import "fmt"

type Pp interface { Pf(string, ...interface{}); Pl(string) }

type Sp struct{}
func (s *Sp) Pf(f string, a ...interface{}) { fmt.Printf(f, a...) }
func (s *Sp) Pl(m string) { fmt.Println(m) }

type Os struct{ p Pp }

type Ot struct{ s *Os }

func (o *Ot) Mn() { o.s.p.Pl("\n1.Add  2.List  3.Update  4.Delete  0.Exit"); o.s.p.Pf("> ") }
func (o *Ot) Re(e E) { o.s.p.Pf("  [%d] %s - $%s\n", e.I, e.N, e.V) }
func (o *Ot) Rm(m string) { o.s.p.Pl(m) }
