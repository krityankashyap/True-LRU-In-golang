package main 

import (
	"fmt"
)

const SIZE= 7;

type Node struct {

Val string
Left *Node
Right *Node

}

type Queue struct {

Head *Node
Tail *Node
Length int

}

type Cache struct {
	Queue Queue
	Hash Hash
}

type Hash map[string]*Node;


func NewCheck() Cache {
  return Cache{Queue: Queue{}, Hash: Hash{}};
}

func NewQueue() Queue {

	Head :=  &Node{}
	Tail := &Node{}

	Head.Right= Tail
	Tail.Left= Head

	return Queue{Head: Head, Tail: Tail};
}

func NewCache() Cache {
	return Cache{Queue: NewQueue(), Hash: Hash{}};
}

func (c* Cache) Check(word string) {
	node:= &Node{}

	if val, ok := c.Hash[word]; ok {
		node= c.Remove(val);
	} else {
		node= &Node{Val: word};
	}
	c.Add(node);
	c.Hash[word]= node;
}

func (c* Cache) Remove(node *Node) *Node {
	fmt.Printf("Removing %s\n", node.Val);
	left:= node.Left;
	right:= node.Right;

	left.Right= right;
	right.Left= left;

	c.Queue.Length--;
	delete(c.Hash, node.Val);

	return node;
}

func (c *Cache) Add(node *Node) {
	fmt.Printf("Adding %s\n", node.Val);

	temp:= c.Queue.Head.Right;

	c.Queue.Head.Right= node;
	node.Left= c.Queue.Head;
	node.Right= temp;
	temp.Left= node;

	c.Queue.Length++;
	if c.Queue.Length > SIZE {
		c.Remove(c.Queue.Tail.Left);
	}
}

func (c *Cache) Display() {
	c.Queue.Display();
}

func (q *Queue) Display() {
	node:= q.Head.Right;
	fmt.Print("Cache: ");
	for i:=0; i<q.Length; i++ {
    fmt.Print(node.Val, "<-->");
		node= node.Right;
	}
}

func main() {
	fmt.Println("Starting cache");

	cache:= NewCache();

	for _,word:= range []string{"parrot", "avacado", "dog", "cat", "dragonfruit", "Humans", "tree", "avacado"}{
		cache.Check(word);
		cache.Display();
	}
}