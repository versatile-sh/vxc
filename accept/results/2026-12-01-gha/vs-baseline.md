# vxaccept on GitHub-hosted runners

Run: https://github.com/versatile-labs/acceptance/actions/runs/46648212785. vxc `f61acca3ad27384cb9581cbbdc6f0a51c42a7c69`, release `vxaccept-f61acca3`, 100 repositories. Started 2026-12-01T12:38:55Z, aggregated 2026-12-01T14:07:33Z (88 min wall).

Timings here are indicative only: GitHub-hosted runners are shared and noisy. Performance claims come from the local measurement queue, never from this run.

## Headline

| Path | Identical | Different | Failed |
| --- | --- | --- | --- |
| vxc-readthrough | 96 | 3 | 1 |
| vxc-migrate | 96 | 3 | 1 |

## Classes

| Class | Repositories |
| --- | --- |
| identical | 96 |
| real difference | 3 |
| tool crash | 1 |

## Robustness per tool

How each side ended on each repository, whatever the verdict.

| Tool | ok | crash | timeout | OOM | environment |
| --- | --- | --- | --- | --- | --- |
| golangci | 99 | 1 | 0 | 0 | 0 |
| vxc-readthrough | 99 | 1 | 0 | 0 | 0 |
| vxc-migrate | 99 | 1 | 0 | 0 | 0 |

## One tool completes, the other fails

| Repository | golangci-lint | vxc side | vxc | Who completes | Reason of the failing side |
| --- | --- | --- | --- | --- | --- |

## Against local `2026-11-28-rerun2`

A verdict is `failed` when the comparison has a failed side. Only the cells that differ are listed.

| Repository | Path | Local | Actions | Class | Reason |
| --- | --- | --- | --- | --- | --- |
| kubernetes/kubernetes | vxc-readthrough | different | identical | identical |  |
| kubernetes/kubernetes | vxc-migrate | different | identical | identical |  |
| netdata/netdata | vxc-readthrough | different | identical | identical |  |
| netdata/netdata | vxc-migrate | different | identical | identical |  |
| yetone/magpie | vxc-readthrough | different | identical | identical |  |
| yetone/magpie | vxc-migrate | different | identical | identical |  |
| photoprism/photoprism | vxc-readthrough | different | identical | identical |  |
| photoprism/photoprism | vxc-migrate | different | identical | identical |  |
| tailscale/tailscale | vxc-migrate | different | identical | identical |  |
| k3s-io/k3s | vxc-readthrough | different | identical | identical |  |
| k3s-io/k3s | vxc-migrate | different | identical | identical |  |
| cockroachdb/cockroach | vxc-readthrough | different | identical | identical |  |
| cockroachdb/cockroach | vxc-migrate | different | identical | identical |  |
| netbirdio/netbird | vxc-readthrough | different | identical | identical |  |
| netbirdio/netbird | vxc-migrate | different | identical | identical |  |
| fatedier/frp | vxc-readthrough | different | identical | identical |  |
| fatedier/frp | vxc-migrate | different | identical | identical |  |
| MHSanaei/3x-ui | vxc-readthrough | different | identical | identical |  |
| MHSanaei/3x-ui | vxc-migrate | different | identical | identical |  |
| wailsapp/wails | vxc-migrate | different | identical | identical |  |
| binwiederhier/ntfy | vxc-readthrough | different | identical | identical |  |
| binwiederhier/ntfy | vxc-migrate | different | identical | identical |  |
| ehang-io/nps | vxc-readthrough | identical | different | real difference | vxc-migrate: missing-finding 1;vxc-readthrough: missing-finding 1 |
| ehang-io/nps | vxc-migrate | identical | different | real difference | vxc-migrate: missing-finding 1;vxc-readthrough: missing-finding 1 |
| podman-container-tools/podman | vxc-readthrough | identical | different | real difference | vxc-migrate: extra-finding 1, message 1;vxc-readthrough: extra-finding 1, message 1 |
| podman-container-tools/podman | vxc-migrate | identical | different | real difference | vxc-migrate: extra-finding 1, message 1;vxc-readthrough: extra-finding 1, message 1 |
| chubin/wttr.in | vxc-migrate | different | identical | identical |  |
| sipeed/picoclaw | vxc-readthrough | different | identical | identical |  |
| sipeed/picoclaw | vxc-migrate | different | identical | identical |  |
| goharbor/harbor | vxc-readthrough | different | identical | identical |  |
| goharbor/harbor | vxc-migrate | different | identical | identical |  |

Same verdict as local in 169 of 200 cells.

## Every repository

| Repository | vxc-readthrough | vxc-migrate | Class | Ran on | Sides (golangci / readthrough / migrate) | Wall | Artifact |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1Panel-dev/1Panel | identical | identical | identical | actions | ok 123s / ok 13s / ok 5s | 2m24s | [vxaccept-1Panel-dev__1Panel](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491920147) |
| 99designs/aws-vault | identical | identical | identical | actions | ok 22s / ok 2s / ok 2s | 0m30s | [vxaccept-99designs__aws-vault](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489248031) |
| abiosoft/colima | identical | identical | identical | actions | ok 22s / ok 3s / ok 1s | 0m31s | [vxaccept-abiosoft__colima](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491775495) |
| alibaba/open-code-review | identical | identical | identical | actions | ok 59s / ok 5s / ok 2s | 1m9s | [vxaccept-alibaba__open-code-review](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488214588) |
| AlistGo/alist | identical | identical | identical | actions | ok 145s / ok 39s / ok 4s | 3m12s | [vxaccept-AlistGo__alist](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489854265) |
| aquasecurity/trivy | identical | identical | identical | actions | ok 259s / ok 41s / ok 24s | 5m29s | [vxaccept-aquasecurity__trivy](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15492060330) |
| authelia/authelia | identical | identical | identical | actions | ok 151s / ok 82s / ok 16s | 4m12s | [vxaccept-authelia__authelia](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488339211) |
| avelino/awesome-go | identical | identical | identical | actions | ok 17s / ok 2s / ok 1s | 0m25s | [vxaccept-avelino__awesome-go](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490255877) |
| beego/beego | identical | identical | identical | actions | ok 66s / ok 33s / ok 1s | 1m43s | [vxaccept-beego__beego](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491475749) |
| binwiederhier/ntfy | identical | identical | identical | actions | ok 84s / ok 35s / ok 2s | 2m4s | [vxaccept-binwiederhier__ntfy](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491175450) |
| caddyserver/caddy | identical | identical | identical | actions | ok 68s / ok 20s / ok 5s | 1m37s | [vxaccept-caddyserver__caddy](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488969954) |
| charmbracelet/bubbletea | identical | identical | identical | actions | ok 16s / ok 3s / ok 2s | 0m24s | [vxaccept-charmbracelet__bubbletea](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488903346) |
| chubin/wttr.in | identical | identical | identical | actions | ok 63s / ok 38s / ok 4s | 1m48s | [vxaccept-chubin__wttr.in](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491120851) |
| cli/cli | identical | identical | identical | actions | ok 92s / ok 9s / ok 4s | 1m48s | [vxaccept-cli__cli](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489804087) |
| cockroachdb/cockroach | identical | identical | identical | actions | ok 307s / ok 47s / ok 48s | 6m45s | [vxaccept-cockroachdb__cockroach](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490730208) |
| danielmiessler/Fabric | identical | identical | identical | actions | ok 179s / ok 41s / ok 2s | 3m45s | [vxaccept-danielmiessler__Fabric](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489454841) |
| derailed/k9s | identical | identical | identical | actions | ok 253s / ok 39s / ok 14s | 5m9s | [vxaccept-derailed__k9s](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15492245607) |
| docker/compose | identical | identical | identical | actions | ok 60s / ok 7s / ok 6s | 1m16s | [vxaccept-docker__compose](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490670742) |
| ehang-io/nps | different | different | real difference | actions | ok 40s / ok 6s / ok 3s | 0m52s | [vxaccept-ehang-io__nps](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490606175) |
| etcd-io/etcd | identical | identical | identical | actions | ok 54s / ok 5s / ok 2s | 1m4s | [vxaccept-etcd-io__etcd](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488944664) |
| ethereum/go-ethereum | identical | identical | identical | actions | ok 184s / ok 52s / ok 18s | 4m18s | [vxaccept-ethereum__go-ethereum](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490555664) |
| evanw/esbuild | identical | identical | identical | actions | ok 32s / ok 5s / ok 2s | 0m42s | [vxaccept-evanw__esbuild](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490795190) |
| fatedier/frp | identical | identical | identical | actions | ok 60s / ok 9s / ok 4s | 1m17s | [vxaccept-fatedier__frp](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489873137) |
| FiloSottile/mkcert | identical | identical | identical | actions | ok 11s / ok 3s / ok 0s | 0m17s | [vxaccept-FiloSottile__mkcert](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489483620) |
| gin-gonic/gin | identical | identical | identical | actions | ok 40s / ok 4s / ok 2s | 0m49s | [vxaccept-gin-gonic__gin](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490033295) |
| github/github-mcp-server | identical | identical | identical | actions | ok 63s / ok 7s / ok 5s | 1m18s | [vxaccept-github__github-mcp-server](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491165358) |
| gitleaks/gitleaks | identical | identical | identical | actions | ok 31s / ok 5s / ok 1s | 0m40s | [vxaccept-gitleaks__gitleaks](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491615441) |
| glanceapp/glance | identical | identical | identical | actions | ok 28s / ok 5s / ok 0s | 0m37s | [vxaccept-glanceapp__glance](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490189235) |
| go-gitea/gitea | identical | identical | identical | actions | ok 283s / ok 153s / ok 25s | 7m44s | [vxaccept-go-gitea__gitea](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489627412) |
| go-gorm/gorm | identical | identical | identical | actions | ok 59s / ok 39s / ok 1s | 1m44s | [vxaccept-go-gorm__gorm](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490431091) |
| go-playground/validator | identical | identical | identical | actions | ok 15s / ok 2s / ok 1s | 0m22s | [vxaccept-go-playground__validator](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490226062) |
| gofiber/fiber | identical | identical | identical | actions | ok 66s / ok 41s / ok 18s | 2m8s | [vxaccept-gofiber__fiber](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489359783) |
| gogs/gogs | identical | identical | identical | actions | ok 79s / ok 9s / ok 2s | 1m33s | [vxaccept-gogs__gogs](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489524196) |
| goharbor/harbor | identical | identical | identical | actions | ok 171s / ok 57s / ok 50s | 4m41s | [vxaccept-goharbor__harbor](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15492031606) |
| gohugoio/hugo | identical | identical | identical | actions | ok 1118s / ok 23s / ok 15s | 19m20s | [vxaccept-gohugoio__hugo](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15492006775) |
| grafana/k6 | identical | identical | identical | actions | ok 112s / ok 59s / ok 55s | 3m50s | [vxaccept-grafana__k6](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491940606) |
| halfrost/LeetCode-Go | identical | identical | identical | actions | ok 43s / ok 6s / ok 4s | 0m56s | [vxaccept-halfrost__LeetCode-Go](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490164748) |
| harness/harness | identical | identical | identical | actions | ok 256s / ok 158s / ok 47s | 7m47s | [vxaccept-harness__harness](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488248501) |
| hashicorp/consul | identical | identical | identical | actions | ok 250s / ok 20s / ok 9s | 4m43s | [vxaccept-hashicorp__consul](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490971501) |
| hashicorp/terraform | identical | identical | identical | actions | ok 213s / ok 13s / ok 6s | 3m55s | [vxaccept-hashicorp__terraform](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489554630) |
| hashicorp/vault | identical | identical | identical | actions | ok 569s / ok 41s / ok 13s | 10m26s | [vxaccept-hashicorp__vault](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490083620) |
| helm/helm | identical | identical | identical | actions | ok 126s / ok 10s / ok 8s | 2m28s | [vxaccept-helm__helm](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15492355635) |
| iawia002/lux | identical | identical | identical | actions | ok 47s / ok 6s / ok 4s | 1m1s | [vxaccept-iawia002__lux](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490332047) |
| IceWhaleTech/CasaOS | identical | identical | identical | actions | ok 34s / ok 1s / ok 0s | 0m38s | [vxaccept-IceWhaleTech__CasaOS](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490410546) |
| infiniflow/ragflow | identical | identical | identical | actions | ok 381s / ok 76s / ok 53s | 8m34s | [vxaccept-infiniflow__ragflow](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489407663) |
| istio/istio | identical | identical | identical | actions | ok 703s / ok 24s / ok 12s | 12m22s | [vxaccept-istio__istio](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15492530091) |
| jesseduffield/lazydocker | identical | identical | identical | actions | ok 23s / ok 3s / ok 1s | 0m30s | [vxaccept-jesseduffield__lazydocker](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488163820) |
| jesseduffield/lazygit | identical | identical | identical | actions | ok 64s / ok 9s / ok 4s | 1m20s | [vxaccept-jesseduffield__lazygit](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489818475) |
| juanfont/headscale | identical | identical | identical | actions | ok 238s / ok 27s / ok 19s | 4m49s | [vxaccept-juanfont__headscale](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491190087) |
| JuliusBrussee/caveman | identical | identical | identical | actions | ok 93s / ok 18s / ok 7s | 2m2s | [vxaccept-JuliusBrussee__caveman](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489548367) |
| junegunn/fzf | identical | identical | identical | actions | ok 14s / ok 3s / ok 1s | 0m21s | [vxaccept-junegunn__fzf](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489818244) |
| k3s-io/k3s | identical | identical | identical | actions | ok 397s / ok 52s / ok 4s | 7m38s | [vxaccept-k3s-io__k3s](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489808764) |
| kubernetes/kubernetes | identical | identical | identical | actions | ok 858s / ok 47s / ok 40s | 15m48s | [vxaccept-kubernetes__kubernetes](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490098518) |
| kubernetes/minikube | identical | identical | identical | actions | ok 224s / ok 24s / ok 5s | 4m16s | [vxaccept-kubernetes__minikube](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491961033) |
| labstack/echo | identical | identical | identical | actions | ok 29s / ok 4s / ok 1s | 0m38s | [vxaccept-labstack__echo](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491245643) |
| MHSanaei/3x-ui | identical | identical | identical | actions | ok 145s / ok 48s / ok 7s | 3m23s | [vxaccept-MHSanaei__3x-ui](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489554400) |
| micro-editor/micro | identical | identical | identical | actions | ok 22s / ok 3s / ok 1s | 0m29s | [vxaccept-micro-editor__micro](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491016013) |
| milvus-io/milvus | identical | identical | identical | actions | ok 407s / ok 55s / ok 75s | 9m1s | [vxaccept-milvus-io__milvus](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488908493) |
| moby/moby | identical | identical | identical | actions | ok 205s / ok 28s / ok 21s | 4m17s | [vxaccept-moby__moby](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490206295) |
| mudler/LocalAI | different | different | tool crash | actions | crash 258s / crash 61s / crash 24s | 5m46s | [vxaccept-mudler__LocalAI](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489382368) |
| multica-ai/multica | identical | identical | identical | actions | ok 249s / ok 25s / ok 21s | 4m59s | [vxaccept-multica-ai__multica](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489436832) |
| nektos/act | identical | identical | identical | actions | ok 49s / ok 7s / ok 5s | 1m4s | [vxaccept-nektos__act](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489343629) |
| netbirdio/netbird | identical | identical | identical | actions | ok 405s / ok 114s / ok 75s | 9m57s | [vxaccept-netbirdio__netbird](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489479452) |
| netdata/netdata | identical | identical | identical | actions | ok 273s / ok 9s / ok 8s | 4m54s | [vxaccept-netdata__netdata](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488033333) |
| ollama/ollama | identical | identical | identical | actions | ok 112s / ok 55s / ok 13s | 3m4s | [vxaccept-ollama__ollama](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489873417) |
| opentofu/opentofu | identical | identical | identical | actions | ok 268s / ok 19s / ok 9s | 4m59s | [vxaccept-opentofu__opentofu](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15492191284) |
| photoprism/photoprism | identical | identical | identical | actions | ok 141s / ok 66s / ok 20s | 3m50s | [vxaccept-photoprism__photoprism](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489661423) |
| pingcap/tidb | identical | identical | identical | actions | ok 4494s / ok 316s / ok 261s | 84m36s | [vxaccept-pingcap__tidb](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15496580549) |
| podman-container-tools/podman | different | different | real difference | actions | ok 131s / ok 116s / ok 111s | 6m1s | [vxaccept-podman-container-tools__podman](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491616025) |
| projectdiscovery/nuclei | identical | identical | identical | actions | ok 283s / ok 48s / ok 5s | 5m39s | [vxaccept-projectdiscovery__nuclei](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490641486) |
| prometheus/prometheus | identical | identical | identical | actions | ok 349s / ok 26s / ok 11s | 6m29s | [vxaccept-prometheus__prometheus](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488909529) |
| QuantumNous/new-api | identical | identical | identical | actions | ok 140s / ok 13s / ok 5s | 2m41s | [vxaccept-QuantumNous__new-api](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489364584) |
| rclone/rclone | identical | identical | identical | actions | ok 215s / ok 32s / ok 24s | 4m35s | [vxaccept-rclone__rclone](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489733243) |
| restic/restic | identical | identical | identical | actions | ok 81s / ok 8s / ok 2s | 1m34s | [vxaccept-restic__restic](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489954824) |
| robertkrimen/otto | different | different | real difference | actions | ok 41s / ok 6s / ok 3s | 0m54s | [vxaccept-robertkrimen__otto](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488704008) |
| router-for-me/CLIProxyAPI | identical | identical | identical | actions | ok 191s / ok 118s / ok 114s | 7m6s | [vxaccept-router-for-me__CLIProxyAPI](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488608662) |
| SagerNet/sing-box | identical | identical | identical | actions | ok 130s / ok 14s / ok 7s | 2m34s | [vxaccept-SagerNet__sing-box](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490630408) |
| schollz/croc | identical | identical | identical | actions | ok 171s / ok 7s / ok 2s | 3m3s | [vxaccept-schollz__croc](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489984586) |
| seaweedfs/seaweedfs | identical | identical | identical | actions | ok 399s / ok 53s / ok 40s | 8m15s | [vxaccept-seaweedfs__seaweedfs](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488779131) |
| segmentio/kafka-go | identical | identical | identical | actions | ok 32s / ok 5s / ok 4s | 0m45s | [vxaccept-segmentio__kafka-go](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488004137) |
| sipeed/picoclaw | identical | identical | identical | actions | ok 172s / ok 67s / ok 26s | 4m28s | [vxaccept-sipeed__picoclaw](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491516579) |
| spf13/cobra | identical | identical | identical | actions | ok 17s / ok 4s / ok 2s | 0m27s | [vxaccept-spf13__cobra](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490213686) |
| spf13/viper | identical | identical | identical | actions | ok 21s / ok 3s / ok 3s | 0m31s | [vxaccept-spf13__viper](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491865666) |
| syncthing/syncthing | identical | identical | identical | actions | ok 84s / ok 40s / ok 6s | 2m14s | [vxaccept-syncthing__syncthing](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490073024) |
| tailscale/tailscale | identical | identical | identical | actions | ok 461s / ok 21s / ok 8s | 8m13s | [vxaccept-tailscale__tailscale](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489642529) |
| Tencent/WeKnora | identical | identical | identical | actions | ok 456s / ok 84s / ok 21s | 9m25s | [vxaccept-Tencent__WeKnora](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488194443) |
| The-Vibe-Company/quivr | identical | identical | identical | actions | ok 108s / ok 10s / ok 5s | 2m7s | [vxaccept-The-Vibe-Company__quivr](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489734904) |
| TheAlgorithms/Go | identical | identical | identical | actions | ok 16s / ok 1s / ok 1s | 0m23s | [vxaccept-TheAlgorithms__Go](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488843756) |
| traefik/traefik | identical | identical | identical | actions | ok 589s / ok 23s / ok 18s | 10m35s | [vxaccept-traefik__traefik](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491425651) |
| usememos/memos | identical | identical | identical | actions | ok 159s / ok 14s / ok 4s | 3m1s | [vxaccept-usememos__memos](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489324142) |
| v2fly/v2ray-core | identical | identical | identical | actions | ok 75s / ok 16s / ok 11s | 1m45s | [vxaccept-v2fly__v2ray-core](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490561413) |
| v2ray/v2ray-core | identical | identical | identical | actions | ok 50s / ok 6s / ok 3s | 1m4s | [vxaccept-v2ray__v2ray-core](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489173907) |
| vxcontrol/pentagi | identical | identical | identical | actions | ok 116s / ok 32s / ok 4s | 2m36s | [vxaccept-vxcontrol__pentagi](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491175533) |
| wagoodman/dive | identical | identical | identical | actions | ok 46s / ok 4s / ok 1s | 0m56s | [vxaccept-wagoodman__dive](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15488454408) |
| wailsapp/wails | identical | identical | identical | actions | ok 51s / ok 5s / ok 5s | 1m4s | [vxaccept-wailsapp__wails](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491275410) |
| Wei-Shaw/sub2api | identical | identical | identical | actions | ok 367s / ok 52s / ok 38s | 7m41s | [vxaccept-Wei-Shaw__sub2api](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490032209) |
| XIU2/CloudflareSpeedTest | identical | identical | identical | actions | ok 15s / ok 3s / ok 0s | 0m21s | [vxaccept-XIU2__CloudflareSpeedTest](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491311005) |
| XTLS/Xray-core | identical | identical | identical | actions | ok 62s / ok 16s / ok 11s | 1m33s | [vxaccept-XTLS__Xray-core](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15490069186) |
| yetone/magpie | identical | identical | identical | actions | ok 85s / ok 5s / ok 5s | 1m38s | [vxaccept-yetone__magpie](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15489111609) |
| zeromicro/go-zero | identical | identical | identical | actions | ok 105s / ok 7s / ok 2s | 1m57s | [vxaccept-zeromicro__go-zero](https://github.com/versatile-labs/acceptance/actions/runs/46648212785/artifacts/15491255826) |
