package main

import (
	"fmt"
	"strconv"
)

type ListNode struct {
	val  int
	next *ListNode
}

func main() {

	var head1 *ListNode = nil
	var head2 *ListNode = nil

	linked_list(&head1, 2)
	linked_list(&head1, 4)
	linked_list(&head1, 3)

	linked_list(&head2, 5)
	linked_list(&head2, 6)
	linked_list(&head2, 4)

	print(head1, head2)

	fmt.Println("sum of two linked list are: ", linked_sum(head1, head2).val)

}

func print(head1 *ListNode, head2 *ListNode) {

	current := head1
	for current != nil {

		fmt.Println("list 1: ", current.val)
		current = current.next
	}

	current = head2
	for current != nil {

		fmt.Println("list 2: ", current.val)
		current = current.next
	}
}
func linked_sum(head1 *ListNode, head2 *ListNode) *ListNode {

	var list1 []string
	current := head1
	for current != nil {

		list1 = append(list1, strconv.Itoa(current.val))
		current = current.next
	}

	var list2 []string
	current = head2
	for current != nil {

		list2 = append(list2, strconv.Itoa(current.val))
		current = current.next
	}

	var num1 string
	for i := len(list1) - 1; i >= 0; i-- {

		num1 += list1[i]
	}

	var num2 string
	for i := len(list2) - 1; i >= 0; i-- {

		num2 += list2[i]
	}

	n1, _ := strconv.Atoi(num1)
	n2, _ := strconv.Atoi(num2)

	var sum ListNode

	sum.val = n1 + n2
	return &sum
}

func linked_list(head1 **ListNode, value int) {

	newNode := &ListNode{val: value}
	if *head1 == nil {

		*head1 = newNode
	} else {

		current := *head1
		for current.next != nil {

			current = current.next
		}
		current.next = newNode
	}
}
