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
1. different lengths -> return false directly
2. Both empty -> Considered an anagram
3. Same runes/characters but different frequencies
4. spaces are counted as a character
5. Uppercase and lowercase are considered different

**Brute-force approach and its cost:**
I haven't really thought of a brute force approach. I thought of using a hash map directly

**Final approach:**
Create a hash map and loop through the first string and push the frequencies of each character. Then loop through the second string and subtract the frequencies. Finally do a loop on the map, if any frequency is more than 0, then it not an anagram, otherwise, return true.

**Time complexity:**
O(n)

**Space complexity:**
O(n)

**What I learned (pattern or Go):**
Not much. It was just good practice to start getting my problem solving skills back after a long stop

**Hints used / solve again?**
Nothing. Just searched how to convert a string to rune slice