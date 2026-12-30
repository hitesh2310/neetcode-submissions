/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
    current := head 
	var prev *ListNode
	prev = nil 

	for current != nil {
		tempNode := &ListNode{}
		tempNode = current.Next
		current.Next = prev
		prev = current
		current = tempNode
	}

	return prev

}
