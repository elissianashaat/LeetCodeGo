func moveZeroes(nums []int)  {
    k, count := 0, 0
    for _, num := range nums {
        if num != 0 {
            nums[k] = num
            k++

        }else{
            count++
        }
    }
    for count > 0 {
        nums[k] = 0
        k++
        count--
    }
}