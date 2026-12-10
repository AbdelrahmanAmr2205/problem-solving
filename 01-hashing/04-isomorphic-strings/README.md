# Isomorphic Strings

Based on [LeetCode 205](https://leetcode.com/problems/isomorphic-strings/).

Two strings, `s` and `t`, are isomorphic if you can get `t` by replacing the
characters in `s`. Return `true` if they are isomorphic.

When you replace a character:

- Replace every copy of it with the same character.
- Don't replace two different characters with the same character.
- A character can stay the same.

## Examples

| `s` | `t` | Result | Why |
| --- | --- | --- | --- |
| `"egg"` | `"add"` | `true` | `e` becomes `a`, and `g` becomes `d`. |
| `"foo"` | `"bar"` | `false` | The first `o` would become `a`, but the second would become `r`. |
| `"badc"` | `"baba"` | `false` | `b` and `d` would both become `b`. |

## Rules

- `s` and `t` have the same length.
- Both strings contain only ASCII characters, so each character is one byte.
- Aim for O(n) time, where n is the length of the strings.

## My notes

**Edge cases:**
1. Empty strings -> return true
2. 

**Brute-force approach and its cost:**

**Final approach:**

**Time complexity:**

**Space complexity:**

**What I learned (pattern or Go):**

**Hints used / solve again?**
