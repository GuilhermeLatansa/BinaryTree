package main

import (
	"fmt"
)

type Node struct {
	Key   int
	Left  *Node
	Right *Node
}

func (n *Node) Insert(k int) {
	if n == nil {
		return
	} else if k < n.Key {
		if n.Left == nil {
			n.Left = &Node{Key: k}
		} else {
			n.Left.Insert(k)
		}
	} else {
		if n.Right == nil {
			n.Right = &Node{Key: k}
		} else {
			n.Right.Insert(k)
		}
	}
}

func (n *Node) Search(k int) *Node {
	if n == nil || n.Key == k {
		return n
	} else if k < n.Key {
		return n.Left.Search(k)
	} else {
		return n.Right.Search(k)
	}

}

func (n *Node) Delete(k int) *Node {
	if n == nil {
		return n
	} else if k < n.Key {
		n.Left = n.Left.Delete(k)
	} else if k > n.Key {
		n.Right = n.Right.Delete(k)
	} else {
		if n.Left == nil {
			return n.Right
		} else if n.Right == nil {
			return n.Left
		}
		minRight := n.Right
		for minRight.Left != nil {
			minRight = minRight.Left
		}
		n.Key = minRight.Key
		n.Right = n.Right.Delete(minRight.Key)
	}
	return n
}

func main() {
	tree := &Node{Key: 50}
	values := []int{30, 70, 20, 40, 60, 80}

	for _, v := range values {
		tree.Insert(v)
	}

	tree.Delete(20)

	for _, key := range []int{20, 30, 50, 70, 90} {
		result := tree.Search(key)
		if result != nil {
			fmt.Printf("Found: %d\n", result.Key)
		} else {
			fmt.Printf("Not Found: %d\n", key)
		}
	}

}
