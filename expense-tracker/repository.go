package main

type Dp struct{ a Aa; c []E }

func (d *Dp) Ga() []E { return d.c }
func (d *Dp) Ax(e E) { d.c = append(d.c, e); d.a.Sv(d.c) }
func (d *Dp) Ux(i int, e E) { d.c[i] = e; d.a.Sv(d.c) }
func (d *Dp) Dx(i int) { d.c = append(d.c[:i], d.c[i+1:]...); d.a.Sv(d.c) }
func (d *Dp) Ln() int { return len(d.c) }
func (d *Dp) Nx() int { return d.Ln() + 1 }
