package twosum

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func BenchmarkTwoSum(b *testing.B) {
	sizes := []int{100, 1000, 10000}

	for _, n := range sizes {
		nums, target := generateTesting(n)

		b.Run(fmt.Sprintf("Size-%d", n), func(b *testing.B) {
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				TwoSum(nums, target)
			}
		})

	}
}

func generateTesting(n int) ([]int, int) {
	nums := make([]int, n)

	for i := 0; i < n; i++ {
		nums[i] = rand.IntN(1_000_000)
	}

	idx1 := rand.IntN(n)
	idx2 := rand.IntN(n)
	for idx1 == idx2 {
		idx2 = rand.IntN(n)
	}

	target := nums[idx1] + nums[idx2]
	return nums, target
}
