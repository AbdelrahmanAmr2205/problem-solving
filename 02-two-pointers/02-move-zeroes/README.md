# Move Zeroes

Based on [LeetCode 283](https://leetcode.com/problems/move-zeroes/).

Given a slice of integers, `nums`, move every `0` to the end. Keep the other
numbers in their original order.

Change `nums` in place. The function doesn't return anything.

## Examples

| `nums` before | `nums` after |
| --- | --- |
| `[0, 1, 0, 3, 12]` | `[1, 3, 12, 0, 0]` |
| `[0]` | `[0]` |

## Rules

- `nums` has at least one element.
- Numbers can be negative.
- Don't create another slice: use O(1) extra space.
- Aim for O(n) time, where n is the length of `nums`.

## My notes

**Approach and complexity:**
The first approach I thought of is having 2 pointers one at length-1 and one at length -2. The right one stops at the first non-zero from the right, while the left one stops at the first 0 from the right. Once both are found, you keep switching the 0 towards the right till it reaches the right index. This approach is correct but has O(n^2) complexity.

My second approach was to search for the first 0 from the left and setting that as the first index. The second index is the first non-zero after the left index. They are then swapped and both indexes are advanced. If right stops at a zero, it is advanced until it reaches a non-zero. This achieves a O(n) compexity and the minimum possible swaps.

**What I learned:**
