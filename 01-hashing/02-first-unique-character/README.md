# First Unique Character in a String

Based on [LeetCode 387](https://leetcode.com/problems/first-unique-character-in-a-string/).

Given a string `s`, return the zero-based index of the first character that
appears exactly once. If there isn't one, return `-1`.

## Examples

| `s` | Result |
| --- | --- |
| `"golang"` | `1` |
| `"swiss"` | `1` |
| `"abab"` | `-1` |

## Rules

- `s` contains only lowercase English letters (`a` to `z`).
- For this version, `s` can be empty. Return `-1` in that case.
- Aim for O(n) time, where n is the length of `s`.

## My notes

**Edge cases:**
No unique character or empty string -> return -1

**Brute-force approach and its cost:**
For each c in s:
    flag = true
    For each t char in s:
        if index of c == index of t:
            continue
        if c == t:
            flag = false
            break
    if flag:
        return index of c
return -1
        
**Final approach:**
initialize array 'freq' of type int with size 26. They array is initialized with zeros
For each c in s:
    freq[c - 97]++  // c - 97 is the position of the character in the alphabet. a - 97 = 0 
For each c in s:
    if freq[c - 97] == 1:
        return index of c
return -1

**Time complexity:**
O(n)

**Space complexity:**
O(1)

**What I learned (pattern or Go):**
A rune is an alias to int32

**Hints used / solve again?**
Nothing
