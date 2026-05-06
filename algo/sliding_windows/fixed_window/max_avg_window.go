package fixed_window

func MaxAvgSubarray(arr []int, windowLen int) float64 {
	sum := 0
	if len(arr) < windowLen {
		for _, num := range arr {
			sum += num
		}
		return float64(sum) / float64(len(arr))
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

	return float64(maxSum) / float64(windowLen)
}
