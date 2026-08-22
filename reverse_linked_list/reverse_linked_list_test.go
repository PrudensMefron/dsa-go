package reverse_linked_list

import "testing"

func BenchmarkReverseLinkedList(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ReverseLinkedList()
	}
}
