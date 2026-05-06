package double_side

func FindTopVolume(arr []int) int {
	maxVolume := 0

	l, r := 0, len(arr)-1

	for l < r {
		minHeight := findMin(arr[l], arr[r])
		dist := r - l

		volume := minHeight * dist
		if volume > maxVolume {
			maxVolume = volume
		}

		if arr[l] >= arr[r] {
			r--
		} else {
			l++
		}
	}
	return maxVolume
}

func findMin(a, b int) int {
	if a > b {
		return b
	}
	return a
}
