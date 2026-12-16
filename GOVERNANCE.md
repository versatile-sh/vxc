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
- The ruleset on `main` requires the `ci-ok` check and one approving review from a code owner. **Exception:**
  organisation administrators can bypass the ruleset, and the maintainers do: a maintainer merges a pull request,
  including their own, without a second approval. The bypass would also skip `ci-ok`; by practice a maintainer merges
  only after `ci-ok` is green. This keeps a two-person team moving. Its cost is that most changes are not reviewed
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
  required today; see the draft below.

## Contribution terms (draft)

**Draft, pending review by a lawyer. Nothing in this section is in force.**

The proposal is that every commit of an outside contribution carries a `Signed-off-by:` trailer (the `-s` flag of
`git commit`), certifying the [Developer Certificate of Origin 1.1](https://developercertificate.org/). The DCO adds no
licence grant, so contributions stay under MIT, and it needs no separate agreement. A DCO check would run on pull
requests from outside contributors only, so the maintainers' own merges are not blocked.

Before it takes effect, a lawyer confirms that a DCO is enough. Relicensing contributions or offering vxc under other
terms would need each contributor's consent or a contributor licence agreement, which a DCO does not give.

## Conduct

Everyone follows the [code of conduct](CODE_OF_CONDUCT.md).
