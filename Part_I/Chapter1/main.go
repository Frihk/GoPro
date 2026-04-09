package main

import (
	"fmt"
)

var _ fmt.Formatter

type shoopinglist struct {
	name     string
	quantity int
	price    int
	cost     int
}
