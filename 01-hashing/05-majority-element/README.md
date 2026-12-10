# Majority Element

Based on [LeetCode 169](https://leetcode.com/problems/majority-element/).

Given a slice of integers, `nums`, return the majority element: the value that
appears more than `len(nums) / 2` times.

## Examples

| `nums` | Result |
| --- | --- |
| `[3, 2, 3]` | `3` |
| `[2, 2, 1, 1, 1, 2, 2]` | `2` |

## Rules

- `nums` has at least one element.
- A majority element always exists.
- Numbers can be negative or zero.
- Aim for O(n) time, where n is the length of `nums`.

## Follow-up

After solving it, try again with O(1) extra space, still in O(n) time.

## My notes

**Approach and complexity:**
The first approach I thought of is building a frequency map for the array's elements, then looping through the map and returning the element whose frequent is greater than half the length of the array. I made this in 2 loops since the map will have far fewer entries than the array so the number of checks will be less than checking in the first loop directly but I'm not sure if this is actually better since there is still the checks of the second loop itself. 
The second approach I thought of is for the follow-up with O(1) extra space. The approach I thought of(though I haven't implemented it) is using quickselect to get the median which is guaranteed to be the majority element.

**What I learned:**
