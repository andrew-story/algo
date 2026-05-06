package fixed_window

func MaxSumSubarray(arr []int, windowLen int) int {
	sum := 0
	if len(arr) < windowLen {
		for _, num := range arr {
			sum += num
		}
		return sum
	}

	for i := range windowLen {
		sum += arr[i]
	}

	maxSum := sum
	pointer := windowLen

	for len(arr) > pointer {
		sum += arr[pointer]
		sum -= arr[pointer-windowLen]
		if maxSum < sum {
			maxSum = sum
		}
		pointer++
	}

	return maxSum
}
