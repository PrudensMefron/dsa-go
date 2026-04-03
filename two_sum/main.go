package twosum

func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))

	for i, num := range nums {
		complement := target - num
		if idx, ok := seen[complement]; ok {
			return []int{idx, i}
		}
		seen[num] = i
	}
	return []int{}
}
