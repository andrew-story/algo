package slow_and_fast

func RemoveDuplicates(arr []int) []int {
	slowPointer, fastPointer := 0, 0

	for len(arr) > fastPointer {
		if arr[slowPointer] != arr[fastPointer] {
			slowPointer++
			arr[slowPointer] = arr[fastPointer]
		}
		fastPointer++
	}

	return arr[:slowPointer+1]
}
