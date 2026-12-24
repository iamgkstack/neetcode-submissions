func twoSum(nums []int, target int) []int {
    freq := make(map[int]int)

	for i, num := range nums {
		ele := target - num

		if idx, ok := freq[ele]; ok {
			return []int{idx, i}
		}

		freq[num] = i
	}

	return nil
}
