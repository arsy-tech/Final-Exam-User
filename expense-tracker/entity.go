package main

type Bl struct{ x E }
type E struct {
	I int    `json:"item"`
	N string `json:"description"`
	V string `json:"value"`
}

func Nb() *Bl                 { return &Bl{} }
func (b *Bl) Wi(i int) *Bl    { b.x.I = i; return b }
func (b *Bl) Wn(n string) *Bl { b.x.N = n; return b }
func (b *Bl) Wv(v string) *Bl { b.x.V = v; return b }
func (b *Bl) Bld() E          { return b.x }
