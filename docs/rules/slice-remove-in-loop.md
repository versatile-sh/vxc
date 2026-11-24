# slice-remove-in-loop

## Why

`s = append(s[:i], s[i+1:]...)` and `slices.Delete(s, i, i+1)` copy every element after `i` one place to the left. Done once, that is fine. Done once per iteration of a loop that keeps going, each removal pays for the whole tail again, so removing k elements from n costs about n times k copies: quadratic. Collect what to drop and compact once, with `slices.DeleteFunc` or a write index: one pass, whatever the number of removals.

The rule reports the removal when the slice outlives the iteration and the loop goes on after it. It is quiet when a `break`, `return` or `goto` follows the removal in its block (a find-and-remove-one loop), when the slice is declared inside the loop, when the slice is an index expression such as `m[k]` (a different slice per key), inside a function literal, in test files and in generated files. A function of the same file whose name starts with `remove` or `delete` and that takes and returns the slice type counts as a removal too; one in another file is not seen.

## Examples

- incorrect: lint/rules/sliceremove/testdata/src/example.com/m/remove.go
- correct: lint/rules/sliceremove/testdata/src/example.com/m/fine.go
