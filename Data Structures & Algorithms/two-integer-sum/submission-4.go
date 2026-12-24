func twoSum(nums []int, target int) []int {
	compliment := make(map[int]int)

	for i := range nums {
		ele := target - nums[i]

		if idx, ok := compliment[ele]; ok {
			return []int{idx, i}
		}

		compliment[nums[i]] = i
	}

	return nil
}
