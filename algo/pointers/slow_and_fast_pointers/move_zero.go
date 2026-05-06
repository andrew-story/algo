package slow_and_fast

func MoveZero(arr []int) []int {
	slowPointer, fastPointer := 0, 0
	for len(arr) > fastPointer {
		if arr[fastPointer] != 0 {
			arr[slowPointer], arr[fastPointer] = arr[fastPointer], arr[slowPointer]
			slowPointer++
		}

		fastPointer++
	}

	return arr
}
