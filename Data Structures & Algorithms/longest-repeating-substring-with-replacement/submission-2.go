func characterReplacement(s string, k int) int {
	left := 0
	freq := make([]int, 26)
	maxLen := 0
	maxFreq := 0

	for right := 0; right < len(s); right++ {
		idx := s[right] - 'A'

		freq[idx]++

		if freq[idx] > maxFreq {
			maxFreq = freq[idx]
		}

		for (right - left + 1) - maxFreq > k {
			freq[s[left]-'A']--
			left++
		}

		if right - left + 1 > maxLen {
			maxLen = right - left + 1
		}
	}

	return maxLen
}
