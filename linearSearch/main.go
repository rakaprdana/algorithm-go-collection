package linearsearch

func LinearSearch(arr []int, target int) (int, int) {
	for i, v := range arr {
		if v == target {
			return i, v
		}
	}

	return -1, -1
}
