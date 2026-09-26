/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
    slow := head
	fast := head

	//Mid
	for fast.Next!= nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	
	fmt.Println("slow is now at mid", slow.Val)

	
	//Reverse 
	current := slow.Next
	slow.Next = nil 
	var prev *ListNode
	prev = nil 
	for current != nil {
		var tempNode *ListNode
		tempNode = current.Next
		current.Next = prev
		prev = current
		current = tempNode
	}

	//Merge 
	current1 := head 
	current2 := prev
	counter := 0 
	var temp1 *ListNode
	var temp2 *ListNode
	 
	for current1!=nil && current2!=nil {
		
		if counter %2 == 0 {
			temp1 = current1.Next
			current1.Next = current2
			current1 = temp1
		}else {
			temp2 = current2.Next
			current2.Next = current1
			current2 = temp2
		}
		counter++
	}
	

}
