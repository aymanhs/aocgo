package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	lines := kit.Lines()
	_ = lines
	kit.P1(0)
}
