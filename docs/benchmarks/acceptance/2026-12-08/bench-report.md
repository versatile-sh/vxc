# GitHub-hosted 4-vCPU runners, both tools in one job per repository and wave, 3 runs, median of same-job ratios; indicative

- **Release:** `vxaccept-9ccb1ec9` (vxc `9ccb1ec9131f`) | **Go:** `go version go1.27.3 linux/amd64` | **golangci-lint:** `golangci-lint has version 2.15.0 built with go1.27.3 from (unknown, modified: ?, mod sum: "h1:w94zf8HAYI7hm3164kwKsvZRuqXvY+YxeFoTbu1OLg8=") on (unknown)`
- **Benchmark run:** https://github.com/versatile-labs/acceptance/actions/runs/48100731112
- **Parity reference:** https://github.com/versatile-labs/acceptance/actions/runs/48100708524
- **Runner label:** `ubuntu-latest` | **Total jobs collected:** 438 | **Global modal CPU:** `AMD EPYC 7763 64-Core Processor` (4 vCPU)

## Runner hardware distribution

| CPU model | vCPUs | Jobs | RAM MiB (min / max) |
| --- | --- | --- | --- |
| AMD EPYC 7763 64-Core Processor | 4 | 126 | 15983 / 15983 |
| AMD EPYC 9V74 80-Core Processor | 4 | 122 | 15983 / 15987 |
| AMD EPYC 9V45 96-Core Processor | 4 | 72 | 15983 / 15983 |
| Intel(R) Xeon(R) 6975P-C | 4 | 64 | 15700 / 15700 |
| INTEL(R) XEON(R) PLATINUM 8573C | 4 | 38 | 15982 / 15982 |
| Intel(R) Xeon(R) 6973P-C | 4 | 10 | 15982 / 15982 |
| Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 4 | 6 | 15982 / 15982 |

> **Memory** is the peak of the whole process tree (cgroup v2 `memory.peak`, page cache included), not the largest single process; the largest single-process RSS (`time -v`) is kept in `bench-summary.json`. Repositories marked `*` are ones where `vxlint` delegated to `golangci-lint` for linters it does not port: their wall, CPU and memory include a full `golangci-lint` run next to the typed engine.

## A/A noise check

Same tool run twice (`main` vs `aa`) inside one job on one runner, in alternating order by wave, matched by the toolchain cohort. Each band needs 3 pairs from at least 2 repositories per tool. The largest observed deviation has a 5% floor. Native and fallback have independent bands.

| Repository | Tool | Phase | CPU model | Pairs | Wall ratio (med / min..max) | CPU ratio (med / min..max) | Mem ratio (med / min..max) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| gohugoio/hugo | golangci | cold | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3 | 1.002x (1.001..1.007) | 1.001x (1.001..1.006) | 0.983x (0.954..1.036) |
| gohugoio/hugo | golangci | edit | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3 | 1.024x (0.942..1.030) | 1.007x (0.899..1.010) | 0.992x (0.887..1.027) |
| gohugoio/hugo | golangci | noop | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3 | 0.981x (0.952..1.020) | 0.985x (0.955..0.995) | 1.001x (0.984..1.032) |
| gohugoio/hugo | vxc | cold | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3 | 1.008x (0.966..1.049) | 0.987x (0.987..1.024) | 1.032x (1.000..1.044) |
| gohugoio/hugo | vxc | edit | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3 | 1.007x (1.006..1.049) | 0.994x (0.994..1.028) | 0.881x (0.828..1.085) |
| gohugoio/hugo | vxc | noop | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3 | 1.014x (0.965..1.067) | 1.012x (0.970..1.049) | 0.986x (0.986..0.998) |
| spf13/cobra | golangci | cold | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3 | 1.032x (0.988..1.032) | 1.040x (0.996..1.040) | 0.969x (0.960..1.011) |
| spf13/cobra | golangci | edit | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3 | 1.018x (0.993..1.033) | 1.040x (0.988..1.040) | 1.041x (0.972..1.071) |
| spf13/cobra | golangci | noop | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3 | 1.019x (1.000..1.019) | 1.010x (0.983..1.010) | 1.007x (0.988..1.034) |
| spf13/cobra | vxc | cold | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3 | 1.126x (0.944..1.202) | 1.006x (0.962..1.027) | 1.042x (1.025..1.082) |
| spf13/cobra | vxc | edit | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3 | 0.958x (0.958..1.175) | 0.956x (0.956..1.033) | 0.993x (0.961..1.150) |
| spf13/cobra | vxc | noop | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3 | 0.900x (0.800..2.000) | 1.000x (1.000..1.000) | 1.002x (0.972..1.057) |

- 4 vCPU · ubuntu-latest · native · cold/cpu · ±5.0% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · cold/mem · ±8.2% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · cold/wall · ±20.2% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · edit/cpu · ±11.2% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · edit/mem · ±20.8% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · edit/wall · ±17.5% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · noop/cpu · ±5.0% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · noop/mem · ±5.7% (6/6 pairs)
- 4 vCPU · ubuntu-latest · native · noop/wall · ±100.0% (6/6 pairs)

## Tool failures

A timeout, OOM or crash of one tool is a result, not a missing data point. Counts include every job (main and A/A slots); a repository with any failure is listed as `tool-failed` and left out of the medians.

| Tool | Repositories failed | Cold | Edited | Unchanged | Timeout | OOM | Crash |
| --- | --- | --- | --- | --- | --- | --- | --- |
| golangci | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| vxc | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

## Overall summary (native lint only)

Comparable repositories: **67 / 100** (not comparable: 33 — tool failed: 0, same-work: 27, machine or toolchain mismatch inside a job: 0, not paired in one job: 0, fewer than 3 valid runs: 0, missing: 6). vxlint delegated to golangci-lint in 0 comparable repositories (marked `*`).

| Phase | Metric | Median ratio (gl/vxc) | Geomean | Min / Max | vxc faster | Tie | vxc slower | Not assessed |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| cold | wall | **6.80x** | 6.33x | 1.32x / 41.46x | 52 | 0 | 0 | 15 |
| cold | cpu | **7.76x** | 7.43x | 1.34x / 44.72x | 52 | 0 | 0 | 15 |
| cold | mem | **3.55x** | 3.39x | 0.99x / 13.14x | 50 | 2 | 0 | 15 |
| edit | wall | **2.57x** | 2.75x | 1.27x / 11.88x | 52 | 0 | 0 | 15 |
| edit | cpu | **2.78x** | 3.39x | 1.32x / 18.71x | 52 | 0 | 0 | 15 |
| edit | mem | **1.98x** | 2.27x | 0.64x / 12.81x | 47 | 5 | 0 | 15 |
| noop | wall | **1.97x** | 2.12x | 1.07x / 6.00x | 23 | 27 | 0 | 17 |
| noop | cpu | **2.52x** | 2.53x | 1.25x / 6.29x | 52 | 0 | 0 | 15 |
| noop | mem | **1.18x** | 1.21x | 0.50x / 2.72x | 34 | 5 | 11 | 17 |

## Fallback only (separate from native)

- cold: no comparable fallback pairs.
- edit: no comparable fallback pairs.
- noop: no comparable fallback pairs.

**Single-CPU check** (`AMD EPYC 7763 64-Core Processor`): 2 repositories.

## Repositories where vxc is slower (wall time, outside A/A noise)

### Cold (0)

None.

### Edit (0)

None.

### Noop (0)

None.

## Per-repository results — cold

| Repository | CPU model | N (gl/vx) | golangci wall min/med/max (s) | vxc wall min/med/max (s) | Wall ratio | CPU ratio | Mem ratio | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| pingcap/tidb | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| traefik/traefik | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 591.28 / **617.41** / 845.67 | 25.53 / **28.03** / 39.12 | 21.62x | 21.26x | 3.88x | native |
| gohugoio/hugo | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 860.95 / **1082.12** / 1101.29 | 20.47 / **26.10** / 26.82 | 41.46x | 44.72x | 13.14x | native |
| tailscale/tailscale | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 463.33 / **613.85** / 757.87 | 18.80 / **23.19** / 35.36 | 24.65x (not assessed) | 30.22x (not assessed) | 10.64x (not assessed) | native |
| kubernetes/kubernetes | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 690.00 / **865.20** / 878.35 | 37.78 / **45.31** / 46.17 | 19.02x | 20.66x | 7.20x | native |
| hashicorp/vault | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 451.27 / **529.31** / 568.46 | 39.48 / **49.59** / 52.59 | 11.43x (not assessed) | 13.57x (not assessed) | 4.37x (not assessed) | native |
| istio/istio | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 493.27 / **574.19** / 652.90 | 23.38 / **23.79** / 28.51 | 22.90x | 27.49x | 11.31x | native |
| k3s-io/k3s | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 285.18 / **320.36** / 412.28 | 40.31 / **47.85** / 62.19 | 6.70x | 9.82x | 10.76x | native |
| cockroachdb/cockroach | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| netdata/netdata | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| moby/moby | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 138.30 / **139.18** / 212.39 | 19.68 / **20.20** / 30.46 | 6.97x | 7.24x | 5.42x | native |
| milvus-io/milvus | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| aquasecurity/trivy | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 235.57 / **250.13** / 296.91 | 42.96 / **48.02** / 53.85 | 5.48x | 6.79x | 5.79x | native |
| go-gitea/gitea | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 207.26 / **211.38** / 240.14 | 24.98 / **25.68** / 29.80 | 8.23x (not assessed) | 8.76x (not assessed) | 4.41x (not assessed) | native |
| yetone/magpie | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| mudler/LocalAI | - | 0/0 | - | - | - | - | - | same-work: parity run failed: golangci, vxc-readthrough |
| seaweedfs/seaweedfs | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| Tencent/WeKnora | - | 0/0 | - | - | - | - | - | same-work: parity verdict is known |
| infiniflow/ragflow | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| harness/harness | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| Wei-Shaw/sub2api | AMD EPYC 7763 64-Core Processor | 3/3 | 313.98 / **320.77** / 330.32 | 46.18 / **47.13** / 48.03 | 6.80x (not assessed) | 6.52x (not assessed) | 2.25x (not assessed) | native |
| photoprism/photoprism | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (3) |
| netbirdio/netbird | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (2) |
| multica-ai/multica | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 145.29 / **160.01** / 164.33 | 17.39 / **17.62** / 17.79 | 9.08x | 9.95x | 3.51x | native |
| router-for-me/CLIProxyAPI | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 141.25 / **160.94** / 205.24 | 20.65 / **23.96** / 28.43 | 6.84x | 7.39x | 2.42x | native |
| hashicorp/consul | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 259.95 / **322.92** / 324.15 | 24.15 / **29.59** / 29.78 | 10.88x | 11.87x | 5.29x | native |
| hashicorp/terraform | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 222.78 / **264.97** / 267.41 | 21.26 / **24.39** / 25.01 | 10.59x (not assessed) | 12.08x (not assessed) | 4.77x (not assessed) | native |
| opentofu/opentofu | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 157.40 / **158.36** / 160.54 | 14.12 / **14.15** / 14.72 | 11.15x (not assessed) | 12.40x (not assessed) | 5.98x (not assessed) | native |
| halfrost/LeetCode-Go | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 26.26 / **28.12** / 41.12 | 3.20 / **3.61** / 4.88 | 8.21x | 9.30x | 3.58x | native |
| goharbor/harbor | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| podman-container-tools/podman | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| ethereum/go-ethereum | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 126.11 / **188.33** / 193.09 | 45.89 / **65.81** / 68.49 | 2.82x | 3.44x | 3.93x | native |
| jesseduffield/lazygit | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3/3 | 43.80 / **48.90** / 62.68 | 5.45 / **6.28** / 7.14 | 8.04x | 8.69x | 3.55x | native |
| v2fly/v2ray-core | - | 0/0 | - | - | - | - | - | same-work: cold normalized diagnostics differ between tools; edit normalized diagnostics differ between tools; noop normalized diag |
| SagerNet/sing-box | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 108.59 / **162.58** / 165.51 | 30.74 / **46.40** / 47.75 | 3.53x | 3.76x | 2.61x | native |
| rclone/rclone | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 110.63 / **115.00** / 134.34 | 18.32 / **18.70** / 22.36 | 6.04x | 7.18x | 4.33x | native |
| ollama/ollama | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 98.31 / **102.12** / 107.05 | 48.24 / **50.42** / 50.85 | 2.04x | 3.45x | 2.25x | native |
| QuantumNous/new-api | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| MHSanaei/3x-ui | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| cli/cli | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6973P-C | 3/3 | 64.11 / **66.07** / 92.72 | 6.42 / **6.43** / 8.92 | 10.29x (not assessed) | 11.33x (not assessed) | 5.35x (not assessed) | native |
| projectdiscovery/nuclei | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 247.36 / **256.03** / 321.71 | 50.47 / **51.22** / 62.23 | 5.00x (not assessed) | 9.80x (not assessed) | 4.19x (not assessed) | native |
| etcd-io/etcd | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 31.54 / **37.13** / 48.98 | 4.17 / **4.32** / 5.83 | 8.40x (not assessed) | 8.78x (not assessed) | 3.64x (not assessed) | native |
| authelia/authelia | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 125.89 / **182.40** / 192.04 | 51.66 / **66.56** / 70.96 | 2.71x (not assessed) | 4.77x (not assessed) | 2.22x (not assessed) | native |
| XTLS/Xray-core | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3/3 | 44.88 / **63.01** / 70.48 | 33.97 / **47.88** / 52.97 | 1.32x | 1.34x | 1.12x | native |
| zeromicro/go-zero | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 93.75 / **140.97** / 148.92 | 7.55 / **11.91** / 12.25 | 12.16x | 13.45x | 5.78x | native |
| The-Vibe-Company/quivr | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 54.08 / **70.67** / 89.96 | 6.42 / **8.50** / 10.33 | 8.42x (not assessed) | 9.35x (not assessed) | 3.35x (not assessed) | native |
| grafana/k6 | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 62.73 / **78.40** / 96.68 | 46.47 / **58.35** / 70.08 | 1.35x | 1.39x | 1.10x | native |
| sipeed/picoclaw | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| kubernetes/minikube | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 118.11 / **131.43** / 206.31 | 13.67 / **14.31** / 23.30 | 8.85x | 9.62x | 7.23x | native |
| AlistGo/alist | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| 1Panel-dev/1Panel | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| prometheus/prometheus | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 329.50 / **361.81** / 399.68 | 26.26 / **28.80** / 32.79 | 12.55x | 13.47x | 7.09x | native |
| vxcontrol/pentagi | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 123.00 / **146.67** / 155.27 | 39.85 / **48.85** / 49.40 | 3.09x | 6.27x | 3.15x | native |
| JuliusBrussee/caveman | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6973P-C | 3/3 | 58.12 / **68.73** / 84.06 | 39.42 / **42.55** / 52.45 | 1.60x | 1.96x | 1.50x | native |
| v2ray/v2ray-core | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 28.04 / **29.36** / 31.76 | 17.58 / **17.98** / 20.10 | 1.59x | 1.66x | 1.07x (tie) | native |
| alibaba/open-code-review | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 57.72 / **57.87** / 58.39 | 4.90 / **5.15** / 5.80 | 11.24x | 11.69x | 5.00x | native |
| usememos/memos | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 128.88 / **160.71** / 162.98 | 12.74 / **15.30** / 15.34 | 10.48x (not assessed) | 11.51x (not assessed) | 3.89x (not assessed) | native |
| restic/restic | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 57.56 / **71.85** / 89.57 | 5.88 / **7.70** / 9.16 | 9.78x | 10.16x | 4.17x | native |
| helm/helm | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 113.92 / **130.17** / 176.73 | 11.40 / **12.54** / 17.03 | 10.38x | 11.15x | 6.59x | native |
| syncthing/syncthing | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| derailed/k9s | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 175.65 / **227.60** / 236.97 | 30.60 / **41.49** / 42.37 | 5.71x | 6.53x | 3.61x | native |
| gogs/gogs | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 62.43 / **65.60** / 66.45 | 7.92 / **7.96** / 8.58 | 7.84x | 8.33x | 2.00x | native |
| juanfont/headscale | AMD EPYC 7763 64-Core Processor | 3/3 | 186.49 / **188.39** / 189.83 | 21.51 / **22.11** / 22.52 | 8.52x (not assessed) | 8.91x (not assessed) | 3.55x (not assessed) | native |
| TheAlgorithms/Go | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| docker/compose | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 47.37 / **71.57** / 81.34 | 7.35 / **11.20** / 11.44 | 6.44x | 7.33x | 2.83x | native |
| wailsapp/wails | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| caddyserver/caddy | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 66.35 / **85.39** / 86.33 | 8.96 / **11.43** / 11.60 | 7.41x | 8.07x | 4.92x | native |
| gofiber/fiber | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 58.68 / **82.51** / 88.15 | 34.32 / **50.86** / 53.54 | 1.65x | 1.74x | 1.22x | native |
| fatedier/frp | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| beego/beego | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 59.93 / **60.04** / 84.76 | 31.69 / **32.13** / 43.15 | 1.89x | 3.82x | 4.07x | native |
| github/github-mcp-server | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 45.64 / **51.69** / 68.71 | 6.49 / **8.02** / 10.27 | 6.69x (not assessed) | 7.40x (not assessed) | 2.23x (not assessed) | native |
| binwiederhier/ntfy | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| danielmiessler/Fabric | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3/3 | 151.33 / **158.24** / 186.64 | 41.20 / **42.29** / 49.43 | 3.74x | 8.33x | 6.19x | native |
| segmentio/kafka-go | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| schollz/croc | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 97.37 / **121.60** / 151.64 | 5.31 / **5.76** / 7.85 | 19.32x (not assessed) | 21.45x (not assessed) | 9.72x (not assessed) | native |
| gitleaks/gitleaks | AMD EPYC 9V74 80-Core Processor | 3/3 | 24.99 / **25.07** / 32.44 | 5.00 / **5.38** / 6.51 | 4.98x | 6.99x | 1.98x | native |
| go-gorm/gorm | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 41.76 / **52.65** / 53.58 | 30.34 / **38.79** / 38.82 | 1.38x | 2.10x | 1.46x | native |
| evanw/esbuild | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 21.85 / **27.57** / 28.19 | 3.90 / **4.13** / 4.74 | 5.82x | 7.10x | 1.84x | native |
| nektos/act | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 32.08 / **36.55** / 47.36 | 4.09 / **5.32** / 7.17 | 6.87x | 7.76x | 2.47x | native |
| IceWhaleTech/CasaOS | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| wagoodman/dive | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 43.52 / **46.86** / 48.88 | 5.54 / **5.80** / 6.45 | 7.58x | 8.91x | 3.65x | native |
| robertkrimen/otto | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| charmbracelet/bubbletea | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 8.36 / **8.46** / 12.87 | 1.33 / **1.53** / 2.11 | 6.10x | 6.52x | 2.40x | native |
| iawia002/lux | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| abiosoft/colima | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 16.93 / **17.95** / 22.42 | 2.60 / **2.78** / 3.47 | 6.46x | 6.77x | 2.67x | native |
| labstack/echo | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 16.48 / **19.27** / 19.37 | 2.42 / **2.83** / 3.03 | 6.81x | 7.30x | 2.22x | native |
| chubin/wttr.in | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| gin-gonic/gin | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 30.14 / **31.02** / 36.86 | 3.13 / **3.34** / 4.88 | 9.02x | 9.23x | 4.95x | native |
| micro-editor/micro | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3/3 | 16.60 / **18.69** / 23.76 | 2.49 / **2.99** / 4.40 | 6.25x | 6.51x | 2.13x | native |
| junegunn/fzf | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 10.34 / **10.90** / 15.93 | 7.26 / **7.62** / 11.76 | 1.42x | 1.52x | 0.99x (tie) | native |
| jesseduffield/lazydocker | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| go-playground/validator | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 13.20 / **19.11** / 20.59 | 2.02 / **2.94** / 3.28 | 6.53x | 7.78x | 2.69x | native |
| ehang-io/nps | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (2) |
| 99designs/aws-vault | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| glanceapp/glance | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 20.71 / **23.19** / 24.47 | 4.77 / **5.17** / 5.80 | 4.34x | 5.80x | 2.01x | native |
| spf13/cobra | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 13.34 / **14.00** / 14.00 | 2.74 / **2.78** / 2.82 | 5.04x | 5.79x | 1.59x | native |
| spf13/viper | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 18.21 / **23.30** / 28.20 | 3.06 / **3.94** / 4.85 | 5.91x | 6.22x | 2.55x | native |
| avelino/awesome-go | AMD EPYC 9V74 80-Core Processor | 3/3 | 16.63 / **16.92** / 18.26 | 2.58 / **2.63** / 2.78 | 6.56x | 7.17x | 2.67x | native |
| XIU2/CloudflareSpeedTest | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 10.97 / **12.24** / 18.37 | 1.78 / **1.81** / 2.89 | 6.36x | 6.84x | 2.44x | native |
| FiloSottile/mkcert | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 7.77 / **9.50** / 12.27 | 1.43 / **2.22** / 2.33 | 5.27x | 5.73x | 2.14x | native |

## Per-repository results — edit

| Repository | CPU model | N (gl/vx) | golangci wall min/med/max (s) | vxc wall min/med/max (s) | Wall ratio | CPU ratio | Mem ratio | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| pingcap/tidb | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| traefik/traefik | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 11.26 / **11.82** / 14.87 | 1.53 / **1.62** / 2.31 | 7.30x | 10.17x | 12.81x | native |
| gohugoio/hugo | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 2.62 / **3.41** / 3.64 | 1.22 / **1.50** / 1.53 | 2.27x | 2.39x | 2.31x | native |
| tailscale/tailscale | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 3.96 / **4.02** / 5.80 | 1.73 / **2.09** / 3.04 | 1.92x (not assessed) | 2.12x (not assessed) | 0.88x (not assessed) | native |
| kubernetes/kubernetes | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 32.56 / **40.91** / 41.45 | 8.93 / **10.70** / 11.17 | 3.66x | 3.64x | 11.17x | native |
| hashicorp/vault | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 34.70 / **39.86** / 43.05 | 8.28 / **9.78** / 10.53 | 4.09x (not assessed) | 4.82x (not assessed) | 2.57x (not assessed) | native |
| istio/istio | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 6.02 / **7.30** / 7.46 | 1.95 / **2.04** / 2.57 | 2.95x | 3.54x | 3.18x | native |
| k3s-io/k3s | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 4.35 / **5.59** / 6.36 | 1.59 / **2.00** / 2.23 | 2.79x | 4.09x | 3.84x | native |
| cockroachdb/cockroach | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| netdata/netdata | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| moby/moby | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 13.05 / **13.75** / 20.30 | 5.19 / **5.25** / 7.89 | 2.57x | 2.72x | 2.96x | native |
| milvus-io/milvus | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| aquasecurity/trivy | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 12.44 / **13.39** / 16.13 | 2.17 / **2.37** / 2.77 | 5.73x | 9.72x | 8.19x | native |
| go-gitea/gitea | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 2.17 / **2.21** / 2.85 | 1.34 / **1.41** / 1.84 | 1.57x (not assessed) | 1.90x (not assessed) | 0.64x (not assessed) | native |
| yetone/magpie | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| mudler/LocalAI | - | 0/0 | - | - | - | - | - | same-work: parity run failed: golangci, vxc-readthrough |
| seaweedfs/seaweedfs | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| Tencent/WeKnora | - | 0/0 | - | - | - | - | - | same-work: parity verdict is known |
| infiniflow/ragflow | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| harness/harness | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| Wei-Shaw/sub2api | AMD EPYC 7763 64-Core Processor | 3/3 | 98.26 / **98.31** / 105.47 | 24.37 / **24.62** / 24.94 | 4.03x (not assessed) | 2.78x (not assessed) | 1.80x (not assessed) | native |
| photoprism/photoprism | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (3) |
| netbirdio/netbird | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (2) |
| multica-ai/multica | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 27.95 / **32.73** / 33.25 | 11.71 / **11.97** / 12.22 | 2.72x | 2.39x | 2.11x | native |
| router-for-me/CLIProxyAPI | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 26.04 / **29.09** / 36.92 | 13.16 / **14.50** / 17.12 | 2.01x | 1.97x | 1.65x | native |
| hashicorp/consul | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 3.60 / **4.52** / 4.59 | 1.80 / **2.03** / 2.25 | 2.04x | 2.97x | 1.57x | native |
| hashicorp/terraform | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 5.37 / **6.27** / 6.89 | 1.77 / **2.14** / 2.23 | 3.03x (not assessed) | 4.69x (not assessed) | 3.87x (not assessed) | native |
| opentofu/opentofu | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.53 / **1.53** / 1.60 | 0.91 / **0.94** / 0.99 | 1.63x (not assessed) | 2.22x (not assessed) | 0.73x (not assessed) | native |
| halfrost/LeetCode-Go | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 0.96 / **0.99** / 1.37 | 0.73 / **0.82** / 1.08 | 1.27x | 1.61x | 1.00x (tie) | native |
| goharbor/harbor | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| podman-container-tools/podman | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| ethereum/go-ethereum | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 3.81 / **5.64** / 5.94 | 1.00 / **1.48** / 1.53 | 3.81x | 5.73x | 2.79x | native |
| jesseduffield/lazygit | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3/3 | 7.61 / **8.66** / 11.39 | 2.32 / **2.62** / 3.26 | 3.31x | 3.33x | 2.22x | native |
| v2fly/v2ray-core | - | 0/0 | - | - | - | - | - | same-work: cold normalized diagnostics differ between tools; edit normalized diagnostics differ between tools; noop normalized diag |
| SagerNet/sing-box | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 2.05 / **3.05** / 3.07 | 0.70 / **1.06** / 1.08 | 2.88x | 4.08x | 4.82x | native |
| rclone/rclone | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 6.07 / **6.42** / 7.84 | 1.58 / **1.67** / 2.12 | 3.84x | 5.83x | 4.32x | native |
| ollama/ollama | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 10.93 / **11.98** / 12.44 | 0.87 / **0.92** / 1.06 | 11.88x | 18.71x | 9.83x | native |
| QuantumNous/new-api | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| MHSanaei/3x-ui | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| cli/cli | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6973P-C | 3/3 | 4.07 / **4.60** / 5.62 | 0.91 / **1.02** / 1.52 | 4.47x (not assessed) | 7.04x (not assessed) | 3.37x (not assessed) | native |
| projectdiscovery/nuclei | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 6.91 / **7.69** / 9.67 | 2.39 / **2.48** / 2.96 | 3.10x (not assessed) | 4.29x (not assessed) | 3.36x (not assessed) | native |
| etcd-io/etcd | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.56 / **0.69** / 0.85 | 0.33 / **0.38** / 0.47 | 1.81x (not assessed) | 2.48x (not assessed) | 1.77x (not assessed) | native |
| authelia/authelia | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 10.14 / **13.92** / 15.16 | 5.49 / **6.47** / 7.15 | 2.12x (not assessed) | 2.13x (not assessed) | 1.36x (not assessed) | native |
| XTLS/Xray-core | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3/3 | 3.05 / **4.50** / 4.54 | 1.67 / **2.38** / 2.49 | 1.83x | 1.93x | 1.86x | native |
| zeromicro/go-zero | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 2.66 / **3.65** / 3.99 | 0.84 / **1.09** / 1.15 | 3.35x | 5.34x | 5.74x | native |
| The-Vibe-Company/quivr | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 1.13 / **1.66** / 2.00 | 0.52 / **0.71** / 0.88 | 2.27x (not assessed) | 3.21x (not assessed) | 2.34x (not assessed) | native |
| grafana/k6 | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.70 / **2.12** / 2.54 | 0.87 / **1.12** / 1.26 | 1.95x | 2.70x | 3.67x | native |
| sipeed/picoclaw | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| kubernetes/minikube | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 6.68 / **7.28** / 12.84 | 0.97 / **1.00** / 1.61 | 7.28x | 12.92x | 7.17x | native |
| AlistGo/alist | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| 1Panel-dev/1Panel | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| prometheus/prometheus | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 12.07 / **12.15** / 13.88 | 2.70 / **2.81** / 3.20 | 4.34x | 5.94x | 2.50x | native |
| vxcontrol/pentagi | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 7.47 / **9.80** / 9.81 | 0.77 / **0.86** / 1.01 | 9.71x | 16.39x | 9.88x | native |
| JuliusBrussee/caveman | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6973P-C | 3/3 | 1.03 / **1.10** / 1.36 | 0.68 / **0.77** / 0.90 | 1.51x | 1.89x | 1.18x (tie) | native |
| v2ray/v2ray-core | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 1.42 / **1.53** / 1.62 | 0.81 / **0.89** / 0.89 | 1.82x | 2.05x | 1.86x | native |
| alibaba/open-code-review | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.85 / **1.87** / 2.08 | 0.94 / **0.97** / 1.03 | 1.91x | 2.41x | 1.98x | native |
| usememos/memos | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 8.70 / **9.78** / 10.31 | 3.36 / **3.81** / 3.83 | 2.59x (not assessed) | 2.74x (not assessed) | 1.90x (not assessed) | native |
| restic/restic | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 2.31 / **3.00** / 3.73 | 0.80 / **1.09** / 1.35 | 2.76x | 3.67x | 2.20x | native |
| helm/helm | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 9.17 / **10.04** / 13.11 | 2.20 / **2.59** / 3.42 | 3.88x | 5.49x | 4.55x | native |
| syncthing/syncthing | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| derailed/k9s | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 3.34 / **4.14** / 4.20 | 2.45 / **3.13** / 3.29 | 1.32x | 1.96x | 2.47x | native |
| gogs/gogs | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 3.90 / **4.16** / 4.34 | 1.58 / **1.73** / 1.79 | 2.32x | 2.60x | 1.81x | native |
| juanfont/headscale | AMD EPYC 7763 64-Core Processor | 3/3 | 2.06 / **2.08** / 2.16 | 1.27 / **1.27** / 1.28 | 1.64x (not assessed) | 2.00x (not assessed) | 0.84x (not assessed) | native |
| TheAlgorithms/Go | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| docker/compose | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 4.63 / **7.31** / 8.90 | 2.25 / **3.51** / 3.56 | 2.08x | 1.32x | 1.53x | native |
| wailsapp/wails | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| caddyserver/caddy | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 6.47 / **8.55** / 8.58 | 3.06 / **3.62** / 3.69 | 2.32x | 2.70x | 2.60x | native |
| gofiber/fiber | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 22.38 / **30.62** / 32.75 | 12.89 / **18.39** / 19.25 | 1.70x | 1.76x | 0.99x (tie) | native |
| fatedier/frp | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| beego/beego | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.60 / **0.63** / 0.91 | 0.33 / **0.38** / 0.53 | 1.72x | 2.20x | 1.33x | native |
| github/github-mcp-server | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.02 / **1.30** / 1.64 | 0.58 / **0.71** / 0.91 | 1.80x (not assessed) | 2.01x (not assessed) | 0.96x (not assessed) | native |
| binwiederhier/ntfy | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| danielmiessler/Fabric | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3/3 | 2.85 / **3.17** / 3.84 | 1.13 / **1.25** / 1.52 | 2.53x | 2.70x | 2.35x | native |
| segmentio/kafka-go | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| schollz/croc | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.74 / **0.98** / 1.24 | 0.42 / **0.59** / 0.68 | 1.76x (not assessed) | 2.65x (not assessed) | 1.35x (not assessed) | native |
| gitleaks/gitleaks | AMD EPYC 9V74 80-Core Processor | 3/3 | 0.76 / **0.77** / 0.97 | 0.21 / **0.21** / 0.30 | 3.62x | 5.69x | 3.09x | native |
| go-gorm/gorm | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 1.75 / **2.19** / 2.33 | 0.99 / **1.41** / 1.50 | 1.55x | 1.88x | 1.39x | native |
| evanw/esbuild | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.85 / **1.00** / 1.02 | 0.27 / **0.34** / 0.34 | 3.00x | 3.39x | 1.52x | native |
| nektos/act | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.83 / **1.08** / 1.32 | 0.47 / **0.61** / 0.75 | 1.77x | 2.25x | 0.99x (tie) | native |
| IceWhaleTech/CasaOS | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| wagoodman/dive | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 1.34 / **1.45** / 1.49 | 0.38 / **0.44** / 0.45 | 3.39x | 5.24x | 4.25x | native |
| robertkrimen/otto | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| charmbracelet/bubbletea | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 1.05 / **1.12** / 1.63 | 0.19 / **0.20** / 0.31 | 5.53x | 5.11x | 1.81x | native |
| iawia002/lux | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| abiosoft/colima | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 1.01 / **1.07** / 1.25 | 0.57 / **0.61** / 0.74 | 1.75x | 2.03x | 1.71x | native |
| labstack/echo | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 2.59 / **2.90** / 3.04 | 0.56 / **0.61** / 0.84 | 4.62x | 4.43x | 1.71x | native |
| chubin/wttr.in | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| gin-gonic/gin | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 3.15 / **3.16** / 4.04 | 0.64 / **0.74** / 0.88 | 4.59x | 5.35x | 2.12x | native |
| micro-editor/micro | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.76 / **0.89** / 1.23 | 0.35 / **0.40** / 0.52 | 2.23x | 2.52x | 1.80x | native |
| junegunn/fzf | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 2.59 / **2.62** / 3.70 | 0.47 / **0.58** / 0.72 | 5.14x | 6.90x | 2.67x | native |
| jesseduffield/lazydocker | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| go-playground/validator | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 2.91 / **4.41** / 4.52 | 0.80 / **1.21** / 1.33 | 3.64x | 3.65x | 1.64x | native |
| ehang-io/nps | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (2) |
| 99designs/aws-vault | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| glanceapp/glance | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.65 / **0.73** / 0.78 | 0.31 / **0.36** / 0.37 | 2.10x | 2.54x | 1.63x | native |
| spf13/cobra | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 2.03 / **2.08** / 2.13 | 0.84 / **0.86** / 0.86 | 2.42x | 2.58x | 0.92x (tie) | native |
| spf13/viper | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 2.21 / **3.14** / 3.59 | 1.16 / **1.52** / 1.86 | 1.93x | 2.62x | 1.66x | native |
| avelino/awesome-go | AMD EPYC 9V74 80-Core Processor | 3/3 | 0.46 / **0.46** / 0.53 | 0.17 / **0.17** / 0.19 | 2.71x | 3.81x | 2.55x | native |
| XIU2/CloudflareSpeedTest | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.35 / **0.44** / 0.53 | 0.14 / **0.14** / 0.22 | 2.50x | 3.29x | 1.97x | native |
| FiloSottile/mkcert | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.30 / **0.48** / 0.65 | 0.10 / **0.13** / 0.16 | 3.00x | 3.45x | 1.94x | native |

## Per-repository results — noop

| Repository | CPU model | N (gl/vx) | golangci wall min/med/max (s) | vxc wall min/med/max (s) | Wall ratio | CPU ratio | Mem ratio | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| pingcap/tidb | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| traefik/traefik | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 2.19 / **2.24** / 3.23 | 0.74 / **0.81** / 1.12 | 2.88x | 3.12x | 1.13x | native |
| gohugoio/hugo | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 1.22 / **1.51** / 1.55 | 0.67 / **0.82** / 0.84 | 1.84x (tie) | 2.07x | 0.98x (tie) | native |
| tailscale/tailscale | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 2.19 / **2.67** / 3.91 | 1.13 / **1.40** / 1.79 | 1.94x (not assessed) | 2.26x (not assessed) | 1.25x (not assessed) | native |
| kubernetes/kubernetes | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 6.25 / **7.90** / 7.94 | 4.06 / **4.91** / 5.07 | 1.56x (tie) | 1.79x | 0.86x (vxc slower) | native |
| hashicorp/vault | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 3.36 / **4.05** / 4.17 | 1.49 / **1.82** / 1.83 | 2.25x (not assessed) | 2.91x (not assessed) | 1.16x (not assessed) | native |
| istio/istio | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 2.50 / **2.75** / 3.25 | 1.27 / **1.29** / 1.69 | 1.97x (tie) | 2.44x | 1.13x | native |
| k3s-io/k3s | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 1.64 / **2.01** / 2.47 | 0.76 / **1.02** / 1.04 | 2.16x (not assessed) | 2.76x | 1.45x | native |
| cockroachdb/cockroach | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| netdata/netdata | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| moby/moby | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.50 / **1.57** / 2.42 | 1.38 / **1.44** / 2.33 | 1.09x (tie) | 1.25x | 0.77x (vxc slower) | native |
| milvus-io/milvus | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| aquasecurity/trivy | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 2.21 / **2.51** / 2.97 | 1.66 / **1.87** / 2.12 | 1.34x (tie) | 1.87x | 0.72x (vxc slower) | native |
| go-gitea/gitea | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.87 / **1.95** / 2.37 | 1.02 / **1.05** / 1.44 | 1.83x (not assessed) | 2.20x (not assessed) | 0.85x (not assessed) | native |
| yetone/magpie | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| mudler/LocalAI | - | 0/0 | - | - | - | - | - | same-work: parity run failed: golangci, vxc-readthrough |
| seaweedfs/seaweedfs | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| Tencent/WeKnora | - | 0/0 | - | - | - | - | - | same-work: parity verdict is known |
| infiniflow/ragflow | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| harness/harness | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| Wei-Shaw/sub2api | AMD EPYC 7763 64-Core Processor | 3/3 | 2.37 / **2.39** / 2.40 | 0.99 / **0.99** / 0.99 | 2.41x (not assessed) | 2.91x (not assessed) | 1.15x (not assessed) | native |
| photoprism/photoprism | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (3) |
| netbirdio/netbird | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (2) |
| multica-ai/multica | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.50 / **1.73** / 1.77 | 0.61 / **0.62** / 0.63 | 2.79x | 2.97x | 0.91x (vxc slower) | native |
| router-for-me/CLIProxyAPI | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.79 / **2.02** / 2.58 | 1.04 / **1.26** / 1.53 | 1.69x (tie) | 1.91x | 0.73x (vxc slower) | native |
| hashicorp/consul | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 2.45 / **2.95** / 3.08 | 1.24 / **1.42** / 1.52 | 2.03x (not assessed) | 2.58x | 1.19x | native |
| hashicorp/terraform | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 2.03 / **2.36** / 2.44 | 1.27 / **1.43** / 1.51 | 1.62x (not assessed) | 2.11x (not assessed) | 0.63x (not assessed) | native |
| opentofu/opentofu | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.46 / **1.54** / 1.54 | 0.89 / **0.91** / 0.98 | 1.69x (not assessed) | 2.31x (not assessed) | 0.66x (not assessed) | native |
| halfrost/LeetCode-Go | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 0.90 / **0.91** / 1.29 | 0.68 / **0.73** / 0.98 | 1.32x (tie) | 1.71x | 1.17x | native |
| goharbor/harbor | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| podman-container-tools/podman | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| ethereum/go-ethereum | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.01 / **1.51** / 1.88 | 0.96 / **1.41** / 1.46 | 1.07x (tie) | 1.37x | 0.65x (vxc slower) | native |
| jesseduffield/lazygit | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3/3 | 0.46 / **0.56** / 0.75 | 0.27 / **0.28** / 0.44 | 1.70x (tie) | 1.88x | 1.37x | native |
| v2fly/v2ray-core | - | 0/0 | - | - | - | - | - | same-work: cold normalized diagnostics differ between tools; edit normalized diagnostics differ between tools; noop normalized diag |
| SagerNet/sing-box | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.69 / **1.07** / 1.20 | 0.42 / **0.65** / 0.67 | 1.65x (tie) | 1.87x | 1.18x | native |
| rclone/rclone | AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.31 / **1.41** / 1.79 | 1.26 / **1.30** / 1.57 | 1.08x (tie) | 1.28x | 0.70x (vxc slower) | native |
| ollama/ollama | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 0.82 / **0.83** / 0.86 | 0.63 / **0.64** / 0.70 | 1.28x (tie) | 1.44x | 0.76x (vxc slower) | native |
| QuantumNous/new-api | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| MHSanaei/3x-ui | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| cli/cli | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6973P-C | 3/3 | 1.33 / **1.47** / 1.91 | 0.76 / **0.89** / 1.11 | 1.72x (not assessed) | 2.11x (not assessed) | 1.09x (not assessed) | native |
| projectdiscovery/nuclei | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 1.92 / **1.92** / 2.29 | 0.84 / **0.84** / 1.03 | 2.29x (not assessed) | 2.97x (not assessed) | 1.28x (not assessed) | native |
| etcd-io/etcd | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.36 / **0.45** / 0.55 | 0.17 / **0.19** / 0.25 | 2.20x (not assessed) | 2.75x (not assessed) | 1.51x (not assessed) | native |
| authelia/authelia | AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 1.12 / **1.44** / 1.59 | 0.55 / **0.62** / 0.72 | 2.21x (not assessed) | 2.20x (not assessed) | 1.09x (not assessed) | native |
| XTLS/Xray-core | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.68 / **1.03** / 1.09 | 0.40 / **0.54** / 0.65 | 1.70x (tie) | 1.88x | 1.12x | native |
| zeromicro/go-zero | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.75 / **1.12** / 1.19 | 0.34 / **0.47** / 0.49 | 2.38x | 3.04x | 1.25x | native |
| The-Vibe-Company/quivr | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.66 / **0.88** / 1.10 | 0.28 / **0.37** / 0.47 | 2.36x (not assessed) | 2.91x (not assessed) | 1.19x (not assessed) | native |
| grafana/k6 | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.69 / **0.87** / 1.04 | 0.54 / **0.75** / 0.87 | 1.20x (tie) | 1.28x | 1.04x (tie) | native |
| sipeed/picoclaw | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| kubernetes/minikube | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 1.14 / **1.18** / 1.80 | 0.66 / **0.69** / 1.13 | 1.65x (tie) | 2.18x | 1.10x | native |
| AlistGo/alist | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| 1Panel-dev/1Panel | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| prometheus/prometheus | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 1.90 / **2.01** / 2.41 | 0.99 / **1.07** / 1.24 | 1.94x (tie) | 2.20x | 0.86x (not assessed) | native |
| vxcontrol/pentagi | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 1.05 / **1.27** / 1.33 | 0.52 / **0.56** / 0.66 | 2.02x | 2.62x | 1.05x (tie) | native |
| JuliusBrussee/caveman | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6973P-C | 3/3 | 0.76 / **0.96** / 1.23 | 0.46 / **0.49** / 0.63 | 1.95x (tie) | 2.09x | 1.26x | native |
| v2ray/v2ray-core | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 0.56 / **0.59** / 0.66 | 0.32 / **0.32** / 0.33 | 1.84x (tie) | 1.96x | 1.51x | native |
| alibaba/open-code-review | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.58 / **0.58** / 0.62 | 0.21 / **0.23** / 0.26 | 2.52x | 3.20x | 1.22x | native |
| usememos/memos | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 1.18 / **1.36** / 1.49 | 0.68 / **0.69** / 0.77 | 1.77x (not assessed) | 2.37x (not assessed) | 0.82x (not assessed) | native |
| restic/restic | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.56 / **0.76** / 0.87 | 0.24 / **0.39** / 0.50 | 1.95x (tie) | 2.68x | 1.23x | native |
| helm/helm | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 1.03 / **1.24** / 1.52 | 0.54 / **0.69** / 0.94 | 1.80x (tie) | 2.28x | 0.87x (not assessed) | native |
| syncthing/syncthing | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| derailed/k9s | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 1.70 / **2.09** / 2.18 | 0.87 / **1.09** / 1.13 | 1.93x (tie) | 2.66x | 1.22x | native |
| gogs/gogs | AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.68 / **0.70** / 0.75 | 0.22 / **0.24** / 0.28 | 2.83x | 4.33x | 1.23x | native |
| juanfont/headscale | AMD EPYC 7763 64-Core Processor | 3/3 | 1.67 / **1.69** / 1.88 | 0.89 / **0.90** / 0.91 | 1.90x (not assessed) | 2.17x (not assessed) | 0.76x (not assessed) | native |
| TheAlgorithms/Go | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| docker/compose | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.80 / **1.25** / 1.70 | 0.44 / **0.76** / 0.77 | 1.82x (tie) | 1.80x | 0.99x (tie) | native |
| wailsapp/wails | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| caddyserver/caddy | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.67 / **0.81** / 0.82 | 0.32 / **0.39** / 0.40 | 2.08x | 2.58x | 1.15x | native |
| gofiber/fiber | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.93 / **1.37** / 1.37 | 0.64 / **0.99** / 1.10 | 1.38x (tie) | 1.25x | 0.50x (vxc slower) | native |
| fatedier/frp | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| beego/beego | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.43 / **0.46** / 0.67 | 0.21 / **0.24** / 0.35 | 1.92x (tie) | 2.48x | 1.42x | native |
| github/github-mcp-server | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.69 / **0.83** / 1.08 | 0.18 / **0.23** / 0.31 | 3.61x (not assessed) | 3.79x (not assessed) | 1.76x (not assessed) | native |
| binwiederhier/ntfy | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| danielmiessler/Fabric | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6973P-C | 3/3 | 0.75 / **0.83** / 1.03 | 0.33 / **0.34** / 0.49 | 2.27x | 2.85x | 1.29x | native |
| segmentio/kafka-go | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| schollz/croc | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.50 / **0.65** / 0.80 | 0.20 / **0.25** / 0.31 | 2.58x (not assessed) | 3.13x (not assessed) | 1.25x (not assessed) | native |
| gitleaks/gitleaks | AMD EPYC 9V74 80-Core Processor | 3/3 | 0.38 / **0.38** / 0.48 | 0.13 / **0.13** / 0.18 | 2.92x | 3.74x | 1.93x | native |
| go-gorm/gorm | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.60 / **0.73** / 0.74 | 0.16 / **0.23** / 0.24 | 3.17x | 3.69x | 2.64x | native |
| evanw/esbuild | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.47 / **0.56** / 0.57 | 0.14 / **0.17** / 0.17 | 3.35x | 4.14x | 1.70x | native |
| nektos/act | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.66 / **0.73** / 0.93 | 0.37 / **0.47** / 0.58 | 1.60x (tie) | 2.09x | 0.88x (vxc slower) | native |
| IceWhaleTech/CasaOS | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| wagoodman/dive | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 0.56 / **0.64** / 0.64 | 0.21 / **0.25** / 0.25 | 2.56x | 3.26x | 1.41x | native |
| robertkrimen/otto | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| charmbracelet/bubbletea | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor | 3/3 | 0.19 / **0.21** / 0.29 | 0.07 / **0.07** / 0.10 | 2.90x | 3.08x | 2.12x | native |
| iawia002/lux | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| abiosoft/colima | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 0.61 / **0.69** / 0.76 | 0.10 / **0.11** / 0.14 | 5.55x | 6.29x | 2.65x | native |
| labstack/echo | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.28 / **0.28** / 0.46 | 0.09 / **0.10** / 0.11 | 3.11x | 3.68x | 2.01x | native |
| chubin/wttr.in | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (1) |
| gin-gonic/gin | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.30 / **0.31** / 0.39 | 0.18 / **0.19** / 0.24 | 1.62x (tie) | 2.00x | 0.98x (tie) | native |
| micro-editor/micro | AMD EPYC 9V74 80-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.30 / **0.34** / 0.52 | 0.09 / **0.12** / 0.14 | 3.33x | 4.05x | 2.10x | native |
| junegunn/fzf | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.24 / **0.25** / 0.38 | 0.11 / **0.11** / 0.17 | 2.24x | 2.52x | 2.08x | native |
| jesseduffield/lazydocker | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| go-playground/validator | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V45 96-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 0.27 / **0.41** / 0.43 | 0.11 / **0.14** / 0.15 | 2.73x | 2.95x | 1.69x | native |
| ehang-io/nps | - | 0/0 | - | - | - | - | - | same-work: acceptance reported typecheck diagnostics on golangci (2) |
| 99designs/aws-vault | - | 0/0 | - | - | - | - | - | missing: missing records (golangci=0, vxc=0) |
| glanceapp/glance | AMD EPYC 9V45 96-Core Processor, AMD EPYC 9V74 80-Core Processor | 3/3 | 0.27 / **0.31** / 0.34 | 0.09 / **0.10** / 0.10 | 3.10x | 3.80x | 2.13x | native |
| spf13/cobra | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz | 3/3 | 0.64 / **0.66** / 0.67 | 0.11 / **0.11** / 0.11 | 6.00x | 6.05x | 2.45x | native |
| spf13/viper | AMD EPYC 7763 64-Core Processor, INTEL(R) XEON(R) PLATINUM 8573C | 3/3 | 0.53 / **0.82** / 0.94 | 0.34 / **0.47** / 0.59 | 1.59x (tie) | 1.95x | 0.87x (vxc slower) | native |
| avelino/awesome-go | AMD EPYC 9V74 80-Core Processor | 3/3 | 0.28 / **0.29** / 0.31 | 0.10 / **0.10** / 0.11 | 2.90x | 3.50x | 2.22x | native |
| XIU2/CloudflareSpeedTest | AMD EPYC 7763 64-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.22 / **0.28** / 0.33 | 0.05 / **0.05** / 0.09 | 4.40x | 5.30x | 2.72x | native |
| FiloSottile/mkcert | AMD EPYC 7763 64-Core Processor, AMD EPYC 9V74 80-Core Processor, Intel(R) Xeon(R) 6975P-C | 3/3 | 0.17 / **0.23** / 0.28 | 0.05 / **0.06** / 0.08 | 3.50x | 3.53x | 2.30x | native |

## Not comparable repositories (33)

| Repository | Kind | Reason |
| --- | --- | --- |
| pingcap/tidb | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| cockroachdb/cockroach | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| netdata/netdata | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| milvus-io/milvus | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| yetone/magpie | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| mudler/LocalAI | same-work | parity run failed: golangci, vxc-readthrough |
| seaweedfs/seaweedfs | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| Tencent/WeKnora | same-work | parity verdict is known |
| infiniflow/ragflow | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| harness/harness | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| photoprism/photoprism | same-work | acceptance reported typecheck diagnostics on golangci (3) |
| netbirdio/netbird | same-work | acceptance reported typecheck diagnostics on golangci (2) |
| goharbor/harbor | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| podman-container-tools/podman | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| v2fly/v2ray-core | same-work | cold normalized diagnostics differ between tools; edit normalized diagnostics differ between tools; noop normalized diagnostics differ between tools |
| QuantumNous/new-api | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| MHSanaei/3x-ui | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| sipeed/picoclaw | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| AlistGo/alist | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| 1Panel-dev/1Panel | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| syncthing/syncthing | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| TheAlgorithms/Go | missing | missing records (golangci=0, vxc=0) |
| wailsapp/wails | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| fatedier/frp | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| binwiederhier/ntfy | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| segmentio/kafka-go | missing | missing records (golangci=0, vxc=0) |
| IceWhaleTech/CasaOS | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| robertkrimen/otto | missing | missing records (golangci=0, vxc=0) |
| iawia002/lux | missing | missing records (golangci=0, vxc=0) |
| chubin/wttr.in | same-work | acceptance reported typecheck diagnostics on golangci (1) |
| jesseduffield/lazydocker | missing | missing records (golangci=0, vxc=0) |
| ehang-io/nps | same-work | acceptance reported typecheck diagnostics on golangci (2) |
| 99designs/aws-vault | missing | missing records (golangci=0, vxc=0) |

## Excluded records (vCPU count, or CPU differs inside a job): 0

None — every record ran on the expected vCPU count and matched its job partner.
