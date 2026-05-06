package sort

func MergeSort(arr []int) []int {
	if len(arr) == 1 {
		return arr
	}

	mid := len(arr) / 2
	left := MergeSort(arr[:mid])
	right := MergeSort(arr[mid:])

	return merge(left, right)
}

func merge(left, right []int) []int {
	out := []int{}

	p1, p2 := 0, 0

	for len(left) > p1 && len(right) > p2 {
		if left[p1] >= right[p2] {
			out = append(out, right[p2])
			p2++
		} else {
			out = append(out, left[p1])
			p1++
		}
	}

	out = append(out, left[p1:]...)
	out = append(out, right[p2:]...)
	return out
}
