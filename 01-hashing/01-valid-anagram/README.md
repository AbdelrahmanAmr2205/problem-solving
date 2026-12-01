# Valid Anagram

Based on [LeetCode 242](https://leetcode.com/problems/valid-anagram/), including
its Unicode follow-up.

Given two strings, `s` and `t`, return `true` if you can rearrange the characters
of `s` to get exactly `t`. Use every character exactly once.

## Examples

| `s` | `t` | Result |
| --- | --- | --- |
| `"listen"` | `"silent"` | `true` |
| `"hello"` | `"world"` | `false` |
| `"aab"` | `"abb"` | `false` |

## Rules

- Uppercase and lowercase letters are different characters.
- Spaces count as characters.
- Two empty strings are anagrams.
- Strings can contain any valid Unicode text. For this problem, one Go `rune` is
  one character.
- Aim for O(n) time on average, where n is the combined length of the strings.

## My notes

**Edge cases:**

**Brute-force approach and its cost:**

**Final approach:**

**Time complexity:**

**Space complexity:**

**What I learned (pattern or Go):**

**Hints used / solve again?**
