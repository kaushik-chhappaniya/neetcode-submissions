/**
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func deleteNode(node *ListNode) {
	// we can just remove the current node's reference and point it to next.
	node.Val = node.Next.Val
	node.Next = node.Next.Next
}
