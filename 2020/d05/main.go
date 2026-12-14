package main

import (
	"sort"
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	bin := strings.NewReplacer("F", "0", "B", "1", "L", "0", "R", "1")
	var ids []int
	for _, l := range kit.Lines() {
		id, _ := strconv.ParseInt(bin.Replace(l), 2, 0)
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	kit.P1(ids[len(ids)-1])
	for i := 1; i < len(ids); i++ {
		if ids[i] != ids[i-1]+1 {
			kit.P2(ids[i] - 1)
		}
	}
}
