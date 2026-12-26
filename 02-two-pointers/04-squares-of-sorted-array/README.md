# Squares of a Sorted Array

Based on [LeetCode 977](https://leetcode.com/problems/squares-of-a-sorted-array/).

Given a sorted slice of integers, `nums`, return a new slice with the square of
each number, also sorted from smallest to largest.

## Examples

| `nums` | Result |
| --- | --- |
| `[-4, -1, 0, 3, 10]` | `[0, 1, 9, 16, 100]` |
| `[-7, -3, 2, 3, 11]` | `[4, 9, 9, 49, 121]` |

## Rules

- `nums` has at least one element and is sorted from smallest to largest.
- Numbers can be negative, and values can repeat.
- Aim for O(n) time, where n is the length of `nums`. Squaring everything and
  then sorting takes O(n log n).
- The returned slice doesn't count as extra space.

## My notes

**Approach and complexity:**
Find the point where negative numbers transition into positive numbers. The right index is at the first non-negative number. The left index is the right index minus one. At each step, the absolute value of the element at each of the two indexes is compared and the smaller value gets squared and placed in the new slice. The consumed index is advanced(increment/decrement). If an index goes out of bounds, the loop breaks and the remaining elements are then consumed. 
Complexity: O(n)

**What I learned:**
Searching for the starting point and then advancing in opposite directions. 
