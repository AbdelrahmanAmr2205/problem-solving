# Remove Duplicates from Sorted Array

Based on [LeetCode 26](https://leetcode.com/problems/remove-duplicates-from-sorted-array/).

Given a sorted slice of integers, `nums`, remove the duplicates in place so that
each value appears once. Keep the values in sorted order.

Return `k`, the number of different values. The first `k` elements of `nums`
must hold those values. Anything after them is ignored.

## Examples

| `nums` before | Returned `k` | First `k` elements after |
| --- | --- | --- |
| `[1, 1, 2]` | `2` | `[1, 2]` |
| `[0, 0, 1, 1, 1, 2, 2, 3, 3, 4]` | `5` | `[0, 1, 2, 3, 4]` |

## Rules

- `nums` is sorted from smallest to largest.
- For this version, `nums` can be empty. Return `0` in that case.
- Numbers can be negative.
- Don't create another slice: use O(1) extra space.
- Aim for O(n) time, where n is the length of `nums`.

## My notes

**Approach and complexity:**

**What I learned:**
