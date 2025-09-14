package models

type Record struct {
	Ts  int64
	Val interface{}
	TTL int64
}
