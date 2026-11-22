# nolint-unused

## Why

A `//nolint:rule` that silences nothing is left over from code that changed. It hides the next real finding on that line, and it tells the reader that a rule fires where it does not. The rule reports each such directive so it can be deleted.
