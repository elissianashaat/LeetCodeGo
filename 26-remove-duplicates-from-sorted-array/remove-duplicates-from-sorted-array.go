func removeDuplicates(nums []int) int {
    var k = 0

    for _,  num := range nums {
        if num != nums[k]{ 
            k++
            nums[k] = num 
        } 
    }
    return k + 1
}