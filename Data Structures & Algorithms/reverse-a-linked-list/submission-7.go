/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {

	if head == nil {
		return nil
	}


	var prev *ListNode
	prev = nil 

	current := head 

	for current != nil {
		fmt.Println("current::", current.Val)
		tempNode := &ListNode{}
		tempNode = current.Next
		current.Next = prev 
		prev = current
		current = tempNode
	}

	return prev
}
