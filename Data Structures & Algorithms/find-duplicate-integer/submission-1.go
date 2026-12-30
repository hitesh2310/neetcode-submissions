func findDuplicate(nums []int) int {
    hashMap := make(map[int]bool) 

	for _, num := range nums {

		if _ ,exists := hashMap[num]; exists {
			return num
		}else {
			hashMap[num] = true
		}
	}
	return -1 
}
