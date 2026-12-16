# Runner discovery, constraints and caching (read before changing a matrix or a runner)

Called by `vx-setup` when the pipeline is in scope. Every step ends in a table the user sees before any file changes.

## 1. Find what the user has

| Fact | How to read it | If unreadable |
|---|---|---|
| Runner labels per job | `runs-on:` of every workflow (`grep -n 'runs-on' .github/workflows/*`) | ask |
| Hosted or self-hosted | a `self-hosted` label, or `gh api repos/$R/actions/runners` (needs admin) | assume hosted, say so |
| Runner size | the label (`ubuntu-latest` is 4 vCPU on a public repository, 2 vCPU on a private one; larger runners by name), or `nproc` and `free -g` in a throwaway job | ask for the plan |
| Concurrency limits | `concurrency:` groups, `strategy.max-parallel`, `needs:` chains, the organization plan limit, the self-hosted pool size | ask |
| Matrix | `strategy.matrix` of each job and its leg count | ask |
| Cost basis | private repository on hosted runners bills minutes by runner type; public hosted runners and self-hosted runners bill no minutes | ask for the plan or the price |

## 2. A limit is a question, never a defect

A `max-parallel`, a small matrix, one runner, a serial `needs:` chain or a `concurrency:` group may exist for cost, a licence seat, a shared database, a rate limit or a deploy lock.

1. Before changing one, ask: "why does this limit exist?"
2. Record the answer in the report, next to the job.
3. Change nothing the answer protects. No answer means keep it.

## 3. Cost gate (stop and ask)

Compute the delta of every proposed change against the current pipeline. Stop for an explicit yes, with the numbers, when any of these rises:

| Change | Delta to estimate |
|---|---|
| more matrix legs or shards | legs x median leg minutes, minus today's minutes |
| a larger runner | minutes x the price ratio of the two sizes |
| more concurrent runners on a pool | pool slots held, queue time for other repositories |
| a new or a bigger cache | GB stored against the repository quota (GitHub: 10 GB per repository, entries unused for 7 days expire) |
| a job that now runs more often | runs per day x minutes |

Sharding repays compile and link on every leg, so total CPU minutes usually rise while wall time falls: say so. Present "wall before to after, runner minutes before to after, cost delta". No yes, no change. A change that lowers both cost and wall needs no gate.

## 4. Tests that are neither parallel nor sharded

Propose in this order and measure each step with `bench/bench.md` before keeping it:

1. `-p` and `t.Parallel()` on a runner with spare cores (`tests/audit.md` finds the candidates).
2. vxtest selection on pull requests (`tools/vxtest.md`).
3. vtc shards in a matrix, only where each shard stays above about 60 s and the cost gate passed (`tools/vtc.md`).

## 5. Caches

| Cache | Key and place |
|---|---|
| `GOCACHE` | restore everywhere, save only from protected-branch pushes; key has OS, arch, Go version and the `go.sum` hash; on self-hosted keep it on the disk |
| `GOMODCACHE` | same key, a separate entry |
| vxtest result cache (`-cache`) | a directory outside the workspace; save from protected branches only; the key carries the vxc tag |
| vxlint and vxfmt caches (`-cache-dir`, `VXFMT_CACHE`) | same rule; the typed tier of vxlint is cached per package |
| vtc times (`times merge --out`) | a path outside the workspace: `actions/checkout` runs `git clean` and deletes `.shinsoku/times.json` |

Never compare a run with a restored cache to a run with an empty one. `bench/bench.md` defines cold and hot so both arms are equal.
