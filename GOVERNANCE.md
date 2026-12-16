# Governance

vxc is developed by Versatile (versatile.sh) in the open, under the MIT licence.

## Maintainers

The maintainers are the code owners in [.github/CODEOWNERS](.github/CODEOWNERS): @javabetatester and @gtkatakura.
They review and merge pull requests, triage issues, handle security reports ([SECURITY.md](SECURITY.md)) and cut
releases. A contributor becomes a maintainer by the decision of the existing maintainers, recorded as a change to
CODEOWNERS.

## Decisions

Day-to-day decisions are made in issues and pull requests. A change that needs a decision first is labelled
`status: needs-decision`; a maintainer marks it `status: ready` before work starts ([CONTRIBUTING.md](CONTRIBUTING.md)).
When maintainers disagree, the code owners decide together.

## How changes reach `main`

- Every change reaches `main` through a pull request; `main` refuses force pushes and deletion.
- The `ci-ok` check must pass before a merge.
- The ruleset on `main` asks for one approving review from a code owner. **Exception:** organisation administrators can
  bypass that rule, and the maintainers do: a maintainer merges a pull request, including their own, once `ci-ok` is
  green, without a second approval. This keeps a two-person team moving. Its cost is that most changes are not reviewed
  by a second person, which OpenSSF Scorecard reports under Code-Review. The merge commit records who merged.
- Commits do not have to be signed.

## Releases

A maintainer prepares a release in a pull request and publishes it with `tools/release.sh publish`, which tags the
modules from a maintainer machine. The release workflow (`.github/workflows/release.yml`) then builds the archives,
SBOMs and checksums on a GitHub-hosted runner, attests them and uploads them to the draft release. The release is made
public after the attestations verify. Version tags (`v*`, `*/v*`) are protected: only maintainers can create them, and
nobody can move or delete them.

## Access and continuity

- The `versatile-sh` organisation requires two-factor authentication for every member.
- The repository has more than one administrator, so releases, settings and security advisories do not depend on one
  person.
- Contributions are accepted under the MIT licence of the project (inbound = outbound). No CLA or DCO sign-off is
  required today.

## Conduct

Everyone follows the [code of conduct](CODE_OF_CONDUCT.md).
