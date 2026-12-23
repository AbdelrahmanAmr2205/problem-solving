# Valid Palindrome

Based on [LeetCode 125](https://leetcode.com/problems/valid-palindrome/).

Given a string `s`, return `true` if it reads the same forwards and backwards
after you:

- convert uppercase letters to lowercase
- remove every character that isn't a letter or a digit

## Examples

| `s` | Result | Why |
| --- | --- | --- |
| `"A man, a plan, a canal: Panama"` | `true` | It becomes `"amanaplanacanalpanama"`. |
| `"race a car"` | `false` | It becomes `"raceacar"`. |
| `" "` | `true` | It becomes `""`, which is a palindrome. |

## Rules

- `s` contains only printable ASCII characters.
- Letters are `a` to `z` and `A` to `Z`. Digits are `0` to `9`.
- Aim for O(n) time and O(1) extra space, so don't build a cleaned-up copy of
  the string.

## My notes

**Approach and complexity:**

**What I learned:**
