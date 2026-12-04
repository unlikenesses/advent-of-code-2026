package main

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/unlikenesses/utils"
)

func main() {
	lines := utils.ReadInput()
	// build hashmap
	m := make(map[int]int)
	for _, line := range lines {
		i, _ := strconv.Atoi(line)
		m[i] += 1
	}
	// put in slice
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	// sort it by qty
	sort.Slice(ids, func(i, j int) bool { return m[ids[i]] > m[ids[j]] })

	// get solution
	partOne(ids)
	partTwo(ids)
}

func partOne(ids []int) {
	fmt.Println(ids[0] * ids[1] * ids[2])
}

func partTwo(ids []int) {
	l := len(ids)
	fmt.Println(ids[l-1] * ids[l-2] * ids[l-3])
}
