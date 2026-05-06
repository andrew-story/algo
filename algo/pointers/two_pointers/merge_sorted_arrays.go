package two_pointers

func MergeSortedArrays(arr1, arr2 []int) []int {
	out := []int{}
	p1, p2 := 0, 0

	for len(arr1) > p1 && len(arr2) > p2 {
		if arr1[p1] > arr2[p2] {
			out = append(out, arr2[p2])
			p2++
		} else {
			out = append(out, arr1[p1])
			p1++
		}
	}

	out = append(out, arr1[p1:]...)
	out = append(out, arr2[p2:]...)
	return out
}
