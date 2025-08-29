package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println(isValid("()"))     // true
	fmt.Println(isValid("()[]{}")) // true
	fmt.Println(isValid("(]"))     // false
	fmt.Println(isValid("([])"))   // true
	fmt.Println(isValid("([)]"))   // false
	fmt.Println(isValid("{[]}"))   // true
	fmt.Println(isValid(""))       // true
	fmt.Println(isValid("((("))    // false
	fmt.Println(isValid(")))"))    // false
	fmt.Println(isValid("({[]})")) // true

	fmt.Println("")

	fmt.Println(SplitJobCharacters("idaz-sfmutvi,anggara-sfutqji,dear-sfldbi"))
	fmt.Println("")

	fmt.Println(
		ReverseJobCharacters([]string{
			"idaz", "sfmutvi", "anggara", "sfutqji", "dear", "sfldbi",
		}),
	) // [idaz ivtumfs anggara ijqtufs dear ibdlfs]
	fmt.Println(
		ReverseJobCharacters([]string{
			"kurnia", "sfutqji", "adi", "sfldbi", "anggara", "sfmutvi",
		}),
	) // [kurnia ijqtufs adi ibdlfs anggara ivtumfs]

	fmt.Println("")

	fmt.Println(
		DecryptJobCharacters([]string{
			"idaz", "ivtumfs", "anggara", "ijqtufs", "dear", "ibdlfs",
		}),
	) // [idaz hustler anggara hipster dear hacker]
	fmt.Println(
		DecryptJobCharacters([]string{
			"kurnia", "ijqtufs", "adi", "ibdlfs", "anggara", "ivtumfs",
		}),
	) // [kurnia hipster adi hacker anggara hustler]

	fmt.Println("")

	fmt.Println(
		MakingDreamTeam([]string{"idaz", "hustler", "anggara", "hipster", "dear", "hacker"}),
	) // [[idaz hustler] [anggara hipster] [dear hacker]]
	fmt.Println(
		MakingDreamTeam([]string{"kurnia", "hipster", "adi", "hacker", "anggara", "hustler"}),
	) // [[kurnia hipster] [adi hacker] [anggara hustler]]

	fmt.Println("")

	fmt.Println(StartUpMatchMaking("idaz-sfmutvi,anggara-sfutqji,fika-sfldbi"))
	fmt.Println(StartUpMatchMaking("eko-sfldbi,fajrin-sfmutvi,abdullah-sfutqji,anggara-sfutqji"))
	fmt.Println(StartUpMatchMaking("abdullah-sfldbi,fajrin-sfmutvi,samir-sfldbi,eko-sfmutvi,basil-sfmutvi"))
	fmt.Println(StartUpMatchMaking("samir-sfmutvi,basil-sfutqji,eko-sfmutvi"))
	fmt.Println(StartUpMatchMaking("samir-sfmutvi,basil-sfutqji"))

	fmt.Println("")

	cache := Constructor(2)

	cache.Put(1, 1)           // null
	cache.Put(2, 2)           // null
	fmt.Println(cache.Get(1)) // 1
	cache.Put(3, 3)           // null (evict key 2)
	fmt.Println(cache.Get(2)) // -1
	cache.Put(4, 4)           // null (evict key 1)
	fmt.Println(cache.Get(1)) // -1
	fmt.Println(cache.Get(3)) // 3
	fmt.Println(cache.Get(4)) // 4

	fmt.Println("")

	root := &TreeNode{Val: 1}
	root.Left = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 3}
	root.Right.Left = &TreeNode{Val: 4}
	root.Right.Right = &TreeNode{Val: 5}

	ser := Constructors()
	data := ser.serialize(root)
	fmt.Println("Serialized:", data) // Contoh: "1,2,3,null,null,4,5"

	deser := Constructors()
	ans := deser.deserialize(data)

	// Cek hasil
	fmt.Println(ans.Val)             // 1
	fmt.Println(ans.Left.Val)        // 2
	fmt.Println(ans.Right.Val)       // 3
	fmt.Println(ans.Right.Left.Val)  // 4
	fmt.Println(ans.Right.Right.Val) // 5
}

// ##############################################################################
// ##############################################################################
// ##############################################################################

func isValid(s string) bool {
	if len(s) == 0 {
		return true
	}

	stack := []rune{}
	pairs := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, ch := range s {
		switch ch {
		case '(', '{', '[':
			stack = append(stack, ch)
		case ')', '}', ']':
			if len(stack) == 0 || stack[len(stack)-1] != pairs[ch] {
				return false
			}
			stack = stack[:len(stack)-1] // pop
		}
	}

	return len(stack) == 0
}

// ##############################################################################
// ##############################################################################
// ##############################################################################

func SplitJobCharacters(str string) []string {
	result := []string{}
	pairs := strings.Split(str, ",")
	for _, pair := range pairs {
		parts := strings.Split(pair, "-")
		result = append(result, parts...)
	}
	return result
}

func ReverseJobCharacters(arr []string) []string {
	result := make([]string, len(arr))
	for i, str := range arr {
		if len(str) > 2 && str[:2] == "sf" {
			result[i] = reverseString(str)
		} else {
			result[i] = str
		}
	}
	return result
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func DecryptJobCharacters(arr []string) []string {
	result := make([]string, len(arr))
	for i, s := range arr {
		if len(s) >= 2 && strings.HasSuffix(s, "fs") {
			result[i] = decryptShift(s)
		} else {
			result[i] = s
		}
	}
	return result
}

func decryptShift(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'a' && r <= 'z' {
			if r == 'a' {
				runes[i] = 'z'
			} else {
				runes[i] = r - 1
			}
		} else if r >= 'A' && r <= 'Z' {
			if r == 'A' {
				runes[i] = 'Z'
			} else {
				runes[i] = r - 1
			}
		}
	}
	return string(runes)
}

func MakingDreamTeam(arr []string) [][]string {
	var result [][]string
	for i := 0; i < len(arr); i += 2 {
		if i+1 < len(arr) {
			result = append(result, []string{arr[i], arr[i+1]})
		}
	}
	return result
}

func StartUpMatchMaking(input string) string {
	pairs := strings.Split(input, ",")
	var flatArr []string
	for _, p := range pairs {
		spl := strings.Split(p, "-")
		if len(spl) == 2 {
			flatArr = append(flatArr, spl[0], spl[1])
		}
	}

	reversed := ReverseJobCharacters(flatArr)
	decrypted := DecryptJobCharacters(reversed)
	team := MakingDreamTeam(decrypted)

	if len(team) < 3 {
		return "Minimum 3 members in the team"
	}

	hasHustler := false
	hasHipster := false
	hasHacker := false

	for _, member := range team {
		switch member[1] {
		case "hustler":
			hasHustler = true
		case "hipster":
			hasHipster = true
		case "hacker":
			hasHacker = true
		}
	}

	if hasHustler && hasHipster && hasHacker {
		return "Match your Dream Start-Up Team"
	}

	return "The job composition in the team is not suitable"
}

// ##############################################################################
// ##############################################################################
// ##############################################################################

type Node struct {
	key, value int
	prev, next *Node
}

type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node
	tail     *Node
}

func Constructor(capacity int) LRUCache {
	head := &Node{}
	tail := &Node{}
	head.next = tail
	tail.prev = head

	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}
}

func (c *LRUCache) Get(key int) int {
	if node, found := c.cache[key]; found {
		c.moveToHead(node)
		return node.value
	}
	return -1
}

func (c *LRUCache) Put(key int, value int) {
	if node, found := c.cache[key]; found {
		node.value = value
		c.moveToHead(node)
	} else {
		newNode := &Node{key: key, value: value}
		c.cache[key] = newNode
		c.addNode(newNode)

		if len(c.cache) > c.capacity {
			tail := c.popTail()
			delete(c.cache, tail.key)
		}
	}
}

func (c *LRUCache) addNode(node *Node) {
	node.prev = c.head
	node.next = c.head.next
	c.head.next.prev = node
	c.head.next = node
}

func (c *LRUCache) removeNode(node *Node) {
	prev := node.prev
	next := node.next
	prev.next = next
	next.prev = prev
}

func (c *LRUCache) moveToHead(node *Node) {
	c.removeNode(node)
	c.addNode(node)
}

func (c *LRUCache) popTail() *Node {
	node := c.tail.prev
	c.removeNode(node)
	return node
}

// ##############################################################################
// ##############################################################################
// ##############################################################################

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

type Codec struct{}

func Constructors() Codec {
	return Codec{}
}

func (this *Codec) serialize(root *TreeNode) string {
	if root == nil {
		return ""
	}

	var result []string
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node == nil {
			result = append(result, "null")
			continue
		}

		result = append(result, strconv.Itoa(node.Val))
		queue = append(queue, node.Left, node.Right)
	}

	i := len(result) - 1
	for i >= 0 && result[i] == "null" {
		i--
	}
	result = result[:i+1]

	return strings.Join(result, ",")
}

func (this *Codec) deserialize(data string) *TreeNode {
	if data == "" {
		return nil
	}

	values := strings.Split(data, ",")
	if len(values) == 0 {
		return nil
	}

	val, _ := strconv.Atoi(values[0])
	root := &TreeNode{Val: val}
	queue := []*TreeNode{root}
	i := 1

	for len(queue) > 0 && i < len(values) {
		node := queue[0]
		queue = queue[1:]

		if values[i] != "null" {
			val, _ := strconv.Atoi(values[i])
			node.Left = &TreeNode{Val: val}
			queue = append(queue, node.Left)
		}
		i++
		if i >= len(values) {
			break
		}

		if values[i] != "null" {
			val, _ := strconv.Atoi(values[i])
			node.Right = &TreeNode{Val: val}
			queue = append(queue, node.Right)
		}
		i++
	}

	return root
}
