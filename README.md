# Problem solving in Go

Goal: get back to writing code by hand, learn to recognise the common
problem-solving patterns, and practise Go along the way.

All problems are LeetCode Easy. Numbers in brackets are LeetCode problem numbers.

## Roadmap

Do the topics in order, because later ones build on earlier ones. Within a topic,
the last problem or two usually need more thought.

### 1. Hashing
Trade memory for speed: counting, lookups, mappings.
**Go focus:** maps, the `value, ok` idiom, `range`, bytes vs runes

- [x] Valid Anagram (242)
- [x] First Unique Character in a String (387)
- [ ] Two Sum (1)
- [ ] Isomorphic Strings (205)
- [ ] Majority Element (169)

### 2. Two pointers
Use two indices to avoid nested loops or extra memory.
**Go focus:** slices, changing a slice in place, `len` vs `cap`, swapping values

- [ ] Valid Palindrome (125)
- [ ] Move Zeroes (283)
- [ ] Remove Duplicates from Sorted Array (26)
- [ ] Squares of a Sorted Array (977)
- [ ] Merge Sorted Array (88)

### 3. Sliding window and prefix sums
Reuse earlier work instead of recalculating each range.
**Go focus:** `make`, slicing, type conversions, structs and constructors

- [ ] Maximum Average Subarray I (643)
- [ ] Best Time to Buy and Sell Stock (121)
- [ ] Contains Duplicate II (219)
- [ ] Find Pivot Index (724)
- [ ] Range Sum Query - Immutable (303)

### 4. Stacks and queues
Track unfinished work and process it in the right order.
**Go focus:** slices as stacks, methods, pointer receivers, `strings.Builder`

- [ ] Valid Parentheses (20)
- [ ] Remove All Adjacent Duplicates In String (1047)
- [ ] Backspace String Compare (844)
- [ ] Implement Queue using Stacks (232)
- [ ] Next Greater Element I (496)

### 5. Binary search
Halve the search space, and get the boundaries right.
**Go focus:** loop conditions, integer division, functions as values

- [ ] Binary Search (704)
- [ ] Search Insert Position (35)
- [ ] First Bad Version (278)
- [ ] Find Smallest Letter Greater Than Target (744)
- [ ] Sqrt(x) (69)

### 6. Linked lists
Rewire pointers safely; dummy nodes; fast and slow pointers.
**Go focus:** pointers, `nil`, structs that refer to themselves

- [ ] Reverse Linked List (206)
- [ ] Merge Two Sorted Lists (21)
- [ ] Middle of the Linked List (876)
- [ ] Linked List Cycle (141)
- [ ] Palindrome Linked List (234)

### 7. Recursion and binary trees
Base cases, trusting the recursive call, depth-first and breadth-first search.
**Go focus:** recursion, closures, multiple return values

- [ ] Maximum Depth of Binary Tree (104)
- [ ] Invert Binary Tree (226)
- [ ] Symmetric Tree (101)
- [ ] Path Sum (112)
- [ ] Average of Levels in Binary Tree (637)
- [ ] Diameter of Binary Tree (543)

### 8. Graphs and grids
Apply the same searches to data with cycles, and track visited nodes.
**Go focus:** 2D slices, adjacency lists, arrays and structs as map keys

- [ ] Find the Town Judge (997)
- [ ] Flood Fill (733)
- [ ] Island Perimeter (463)
- [ ] Find if Path Exists in Graph (1971)

### 9. Sorting, heaps and greedy
Let order do the work; make the best local choice and explain why it is safe.
**Go focus:** the `slices` package, comparison functions, interfaces, `container/heap`

- [ ] Assign Cookies (455)
- [ ] Lemonade Change (860)
- [ ] Relative Ranks (506)
- [ ] Last Stone Weight (1046)
- [ ] Kth Largest Element in a Stream (703)

### 10. Dynamic programming and bits
Define the state and transition, then build from smaller answers. Basic bit tricks.
**Go focus:** memoisation with maps and slices, bitwise operators

- [ ] Climbing Stairs (70)
- [ ] Min Cost Climbing Stairs (746)
- [ ] Pascal's Triangle (118)
- [ ] Single Number (136)
- [ ] Counting Bits (338)

Backtracking, harder dynamic programming, tries and advanced graph algorithms
wait until the Medium stage, where most of the good problems for them are.

## Routine for each problem

1. **Understand:** restate the problem and list edge cases.
2. **Plan:** describe a brute-force solution and its cost, then look for a better one.
3. **Code:** write it yourself, with AI autocomplete off.
4. **Test:** trace one example by hand, then run the tests. Add a case of your own.
5. **Review:** fill in the notes, then ask Claude to review correctness,
   complexity and Go style.

If you have made no progress after about 20 minutes, ask for **one hint**. Hints
go in steps: a guiding question, then the pattern, then an outline. Claude
gives the full solution only when you ask for it.

If you needed a hint, solve the problem again from scratch a few days later.
At the end of each topic, redo one problem without looking at your notes. Move
on when you can explain the pattern and when to use it.

## Folder structure

```text
problem-solving/
├── README.md                  # this plan and your progress
├── go.mod                     # one module for everything
└── 01-hashing/
    └── 01-valid-anagram/
        ├── README.md          # problem and your notes
        ├── solution.go        # your code
        └── solution_test.go   # tests
```

Each problem has its own Go package, so names like `ListNode` don't clash.
Folders are added as we reach each problem.

## Running tests

From this folder, create the module once:

```bash
go mod init problem-solving
```

Test one problem:

```bash
go test -v ./01-hashing/01-valid-anagram
```

Test everything:

```bash
go test ./...
```

Format your code:

```bash
go fmt ./...
```
