package main

import "fmt"

func main() {
	// nums := []int{2, 11, 3, 1, 8}

	// fmt.Println(insertion(nums))

	// x,y := check_even_odd(11)
	// fmt.Println(x, y)
	demo_pointers()
}

func insertion(nums []int) []int {
	for i := 1; i < len(nums); i++ {
		for j := i; j > 0 ; j-- {
			if nums[j] < nums[j-1] {
				swap(nums, j, j-1)
			} else {
				break
			}
		}
	}
	return nums
}

func swap (nums []int, a int, b int) {
	temp := nums[a];
	nums[a] = nums[b];
	nums[b] = temp;
}

func check_even_odd(num int) (string, int) {
	if num%2 == 0 {
		return "Even", 0
	} else {
		return "Odd", 1
	}
}

func demo_pointers() {
	i := 120

	var ptr *int = &i

	ptr1 := &i;

	fmt.Println(`Value of i: `, i, `Pointer to i:`, ptr, `Pointer to i:`, ptr1)

	fmt.Println(`Value present at pointer`, *ptr);
}