/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func swapPairs(head *ListNode) *ListNode {
	dummy := &ListNode{Val:0, Next:head}
	prev, curr := dummy, head
    for curr != nil && curr.Next != nil {
		nextPair := curr.Next.Next // we need to save start of the next pair (a,b) (c,d)[this one]

		second := curr.Next //this is second node B
		
		// reverse current pair
		second.Next = curr // point second to first 
		curr.Next = nextPair // first to next pair 's first node
		prev.Next = second 
		
		// update pointers 
		prev = curr // update prev to new first node. 
		curr = nextPair
	}
	return dummy.Next
}
