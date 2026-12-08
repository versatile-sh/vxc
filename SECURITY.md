# Security policy

## Reporting a vulnerability

Report a vulnerability privately through GitHub: open the repository's **Security** tab and choose
**Report a vulnerability** (GitHub private vulnerability reporting, under `security/advisories`). Do not open a public
issue for it.

Include the affected version or commit, the steps to reproduce and the impact you observed. You get an
acknowledgement, and a fix or a decision is shared with you before any public disclosure.

## Supported versions

Fixes land on `main` and ship in the next release. Only the latest release is supported.

## Scope

vxc reads source files and runs the commands named in a benchmark suite you give it. Treat a suite file like a script:
run only suites you trust.
