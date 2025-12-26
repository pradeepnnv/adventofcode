package day2

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func FindSumOfInvalidIds(input string, atLeastTwice bool) float64 {
	sum := 0.0
	ids := strings.Split(input, ",")
	for _, s := range ids {
		// fmt.Println(s)
		r := strings.Split(s, "-")
		// fmt.Printf("Start is %s and end %s\n", r[0], r[1])
		start, err := strconv.ParseFloat(r[0], 64)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		end, err := strconv.ParseFloat(r[1], 64)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		for i := start; i <= end; i++ {
			if !validateId(i, atLeastTwice) {
				// fmt.Printf("%0.0f is invalid id\n", i)
				fmt.Printf("%0.0f-%0.0f has %0.0f as invalid\n", start, end, i)
				sum += i
			}
		}
	}
	return sum
}

func validateId(i float64, atleastTwice bool) bool {
	id := strconv.FormatFloat(i, 'f', 0, 64)
	// var pMap = make(map[string]int)

	// for j := 0; j < len(id)-1; j++ {
	// 	// fmt.Println("Checking for " + id[0:j+1] + " in " + id)
	// 	// if strings.Count(id, id[0:j+1]) == 2 {
	// 	// return false
	// 	pMap[id[0:j+1]] = strings.Count(id, id[0:j+1])
	// 	// }
	// }
	// fmt.Println(pMap)
	// for k, v := range pMap {
	// 	if len(k)%2 != 0 && v == 2 {
	// 		fmt.Println("found " + k + " in " + id + ". So declaring it as invalid")
	// 		return false
	// 	}
	// }

	// fmt.Println(id)

	if !atleastTwice && id[0:len(id)/2] == id[len(id)/2:] {
		return false
	} else if atleastTwice {
		var pMap = make(map[string]int)

		for j := 0; j < len(id); j++ {
			for k := j; k < len(id); k++ {
				// for k:=0;k<
				fmt.Println("Checking for " + id[j:k+1] + " in " + id)
				// if strings.Count(id, id[0:j+1]) == 2 {
				// return false
				//if id is only having more than 2 characters, we don't want to search for single characters
				if len(id) > 2 && len(id[j:k+1]) < 2 {
					continue
				}
				// pMap[id[0:j+1]] = strings.Count(id, id[0:j+1])
				pMap[id[0:j+1]] += getCount(id, id[j:k+1])
			}
		}
		fmt.Println(pMap)
		for k, v := range pMap {
			if len(k)%2 != 0 && v >= 2 {
				// fmt.Println("found " + k + " in " + id + ". So declaring it as invalid")
				// fmt.Printf("Found %s in %s %d number of times. So declaring it as invalid.\n", k, id, v)
				return false
			}
		}
	}
	return true
}

func getCount(s, sc string) int {
	c := 0
	fmt.Println("Searching for " + sc + " in " + s)
	for i := 0; i < len(s)-len(sc); i++ {
		fmt.Printf("inside searching for %s in %s\n", sc, s[i:i+len(sc)])
		if s[i:i+len(sc)] == sc {
			c++
		}
	}
	return c
}
