package two_sum

func twoSum(nums []int, target int) []int {
	var table = make(map[int]int)
	for i, v := range nums {
		needed := target - v
		value, ok := table[needed]
		if ok {
			return []int{i, value}
		}
		table[v] = i
	}
	return []int{}
}
