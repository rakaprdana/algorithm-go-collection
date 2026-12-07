package binarysearch

func BinarySearch(arr []int, target int) int {
	left := 0
	right := len(arr) - 1

	for left <= right {
		mid := left + (right-left)/2

		switch true {
		case arr[mid] == target:
			return mid
		case arr[mid] < target:
			left = mid + 1
		case arr[mid] > target:
			right = mid - 1
		}
	}

	return -1
}
