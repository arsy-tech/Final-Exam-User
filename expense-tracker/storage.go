package main

import ("encoding/json";"os")

type Pv interface { Rd() ([]byte, error); Wr([]byte) error }

type Fp struct{ f string }
func (z *Fp) Rd() ([]byte, error) { return os.ReadFile(z.f) }
func (z *Fp) Wr(d []byte) error { return os.WriteFile(z.f, d, 0644) }

type Aa interface { Ld() []E; Sv([]E) }

type Ja struct{ p Pv }
func (j *Ja) Ld() []E { d, _ := j.p.Rd(); var r []E; json.Unmarshal(d, &r); return r }
func (j *Ja) Sv(e []E) { d, _ := json.Marshal(e); j.p.Wr(d) }
