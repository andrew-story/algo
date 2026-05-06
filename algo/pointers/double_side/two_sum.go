package double_side

import "golang-algo/algo/sort"

func TwoSumPointers(arr []int, target int) []int {
	arr = sort.MergeSort(arr)
	l, r := 0, len(arr)-1

	for l < r {
		res := arr[l] + arr[r]
		if res == target {
			return []int{l, r}
		}

		if res > target {
			r--
		} else {
			l++
		}
	}

	return []int{}
}

func TwoSumMap(arr []int, target int) []int {
	seen := make(map[int]int)
	for idx, num := range arr {
		diff := target - num
		if val, ok := seen[diff]; ok {
			return []int{val, idx}
		}
		seen[num] = idx
	}
	return []int{}
}
