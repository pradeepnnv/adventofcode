package day1

import (
	"log"
	"slices"
	"strconv"

	"github.com/pradeepnnv/adventofcode/common"
)

func CommonIdProductPart1(inputFile string) int {
	input, err := common.ReadInput(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	iMap := make(map[string]int)
	for _, v := range input {
		iMap[v]++
	}
	// fmt.Println(iMap)
	rMap := make(map[int]string)
	for k, v := range iMap {
		rMap[v] = k
	}
	// fmt.Println(rMap)
	keys := make([]int, 0, len(rMap))
	for k := range rMap {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	slices.Reverse(keys)
	// for _, k := range keys {
	// 	fmt.Println(rMap[k])
	// }
	prod := 1
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(rMap[keys[i]])
		if err != nil {
			log.Fatal(err)
		}
		prod = prod * n
	}

	return prod

}
