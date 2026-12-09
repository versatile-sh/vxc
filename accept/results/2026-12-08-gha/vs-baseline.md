# vxaccept on GitHub-hosted runners

Run: https://github.com/versatile-labs/acceptance/actions/runs/48100708524. vxc `9ccb1ec9131f90345e34758da9918834b5f75885`, release `vxaccept-9ccb1ec9`, 100 repositories. Started 2026-12-08T16:01:23Z, aggregated 2026-12-08T17:36:51Z (95 min wall).

Timings here are from the same runner, run sequentially (golangci-lint first, then vxc with warm caches): not a speed comparison. Use `vxaccept-bench.yml` for fair speed and memory measurements.

## Headline

| Path | Identical | Known | Different | Failed |
| --- | --- | --- | --- | --- |
| vxc-readthrough | 90 | 10 | 0 | 0 |
| vxc-migrate | 89 | 11 | 0 | 0 |

## Classes

| Class | Repositories |
| --- | --- |
| identical | 89 |
| known | 11 |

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

A verdict is `failed` when the comparison has a failed side; `known` counts as `identical` here, because the local run is older than the known verdict. Only the cells that differ are listed.

| Repository | Path | Local | Actions | Class | Reason |
| --- | --- | --- | --- | --- | --- |
| kubernetes/kubernetes | vxc-readthrough | different | identical | identical |  |
| kubernetes/kubernetes | vxc-migrate | different | identical | identical |  |
| netdata/netdata | vxc-readthrough | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |
| netdata/netdata | vxc-migrate | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |
| mudler/LocalAI | vxc-readthrough | failed | identical | known | vxc-migrate: 2 known;vxc-readthrough: 2 known |
| mudler/LocalAI | vxc-migrate | failed | identical | known | vxc-migrate: 2 known;vxc-readthrough: 2 known |
| yetone/magpie | vxc-readthrough | different | identical | identical |  |
| yetone/magpie | vxc-migrate | different | identical | identical |  |
| photoprism/photoprism | vxc-readthrough | different | identical | known | vxc-migrate: 2 known;vxc-readthrough: 0 known |
| photoprism/photoprism | vxc-migrate | different | identical | known | vxc-migrate: 2 known;vxc-readthrough: 0 known |
| tailscale/tailscale | vxc-migrate | different | identical | identical |  |
| k3s-io/k3s | vxc-readthrough | different | identical | identical |  |
| k3s-io/k3s | vxc-migrate | different | identical | identical |  |
| cockroachdb/cockroach | vxc-readthrough | different | identical | known | vxc-migrate: 2 known;vxc-readthrough: 2 known |
| cockroachdb/cockroach | vxc-migrate | different | identical | known | vxc-migrate: 2 known;vxc-readthrough: 2 known |
| netbirdio/netbird | vxc-readthrough | different | identical | identical |  |
| netbirdio/netbird | vxc-migrate | different | identical | identical |  |
| robertkrimen/otto | vxc-readthrough | different | identical | identical |  |
| robertkrimen/otto | vxc-migrate | different | identical | identical |  |
| fatedier/frp | vxc-readthrough | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |
| fatedier/frp | vxc-migrate | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |
| MHSanaei/3x-ui | vxc-readthrough | different | identical | identical |  |
| MHSanaei/3x-ui | vxc-migrate | different | identical | identical |  |
| wailsapp/wails | vxc-migrate | different | identical | identical |  |
| binwiederhier/ntfy | vxc-readthrough | different | identical | known | vxc-migrate: 2 known;vxc-readthrough: 2 known |
| binwiederhier/ntfy | vxc-migrate | different | identical | known | vxc-migrate: 2 known;vxc-readthrough: 2 known |
| chubin/wttr.in | vxc-migrate | different | identical | identical |  |
| sipeed/picoclaw | vxc-readthrough | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |
| sipeed/picoclaw | vxc-migrate | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |
| goharbor/harbor | vxc-readthrough | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |
| goharbor/harbor | vxc-migrate | different | identical | known | vxc-migrate: 1 known;vxc-readthrough: 1 known |

Same verdict as local in 169 of 200 cells.

## Every repository

| Repository | vxc-readthrough | vxc-migrate | Class | Ran on | Sides (golangci / readthrough / migrate) | Cell wall (same runner, sequential: not a speed comparison) | Artifact |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1Panel-dev/1Panel | identical | identical | identical | actions | ok / ok / ok | 2m20s | [vxaccept-1Panel-dev__1Panel](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190197673) |
| 99designs/aws-vault | identical | identical | identical | actions | ok / ok / ok | 0m36s | [vxaccept-99designs__aws-vault](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189475579) |
| abiosoft/colima | identical | identical | identical | actions | ok / ok / ok | 0m26s | [vxaccept-abiosoft__colima](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189119513) |
| alibaba/open-code-review | identical | identical | identical | actions | ok / ok / ok | 1m26s | [vxaccept-alibaba__open-code-review](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190296069) |
| AlistGo/alist | identical | identical | identical | actions | ok / ok / ok | 3m15s | [vxaccept-AlistGo__alist](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189718839) |
| aquasecurity/trivy | identical | identical | identical | actions | ok / ok / ok | 5m53s | [vxaccept-aquasecurity__trivy](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189273532) |
| authelia/authelia | identical | identical | identical | actions | ok / ok / ok | 4m34s | [vxaccept-authelia__authelia](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188713336) |
| avelino/awesome-go | identical | identical | identical | actions | ok / ok / ok | 0m21s | [vxaccept-avelino__awesome-go](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16186799348) |
| beego/beego | identical | identical | identical | actions | ok / ok / ok | 1m49s | [vxaccept-beego__beego](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191516000) |
| binwiederhier/ntfy | known | known | known | actions | ok / ok / ok | 2m27s | [vxaccept-binwiederhier__ntfy](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190617034) |
| caddyserver/caddy | identical | identical | identical | actions | ok / ok / ok | 2m19s | [vxaccept-caddyserver__caddy](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190565058) |
| charmbracelet/bubbletea | identical | identical | identical | actions | ok / ok / ok | 0m23s | [vxaccept-charmbracelet__bubbletea](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188441143) |
| chubin/wttr.in | identical | identical | identical | actions | ok / ok / ok | 1m17s | [vxaccept-chubin__wttr.in](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189853926) |
| cli/cli | identical | identical | identical | actions | ok / ok / ok | 1m24s | [vxaccept-cli__cli](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189067607) |
| cockroachdb/cockroach | known | known | known | actions | ok / ok / ok | 8m17s | [vxaccept-cockroachdb__cockroach](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188521647) |
| danielmiessler/Fabric | identical | identical | identical | actions | ok / ok / ok | 2m41s | [vxaccept-danielmiessler__Fabric](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189068007) |
| derailed/k9s | identical | identical | identical | actions | ok / ok / ok | 4m18s | [vxaccept-derailed__k9s](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189164789) |
| docker/compose | identical | identical | identical | actions | ok / ok / ok | 1m32s | [vxaccept-docker__compose](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188839705) |
| ehang-io/nps | known | known | known | actions | ok / ok / ok | 0m33s | [vxaccept-ehang-io__nps](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191451578) |
| etcd-io/etcd | identical | identical | identical | actions | ok / ok / ok | 0m54s | [vxaccept-etcd-io__etcd](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189667655) |
| ethereum/go-ethereum | identical | identical | identical | actions | ok / ok / ok | 4m52s | [vxaccept-ethereum__go-ethereum](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188997765) |
| evanw/esbuild | identical | identical | identical | actions | ok / ok / ok | 0m31s | [vxaccept-evanw__esbuild](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188644171) |
| fatedier/frp | known | known | known | actions | ok / ok / ok | 1m12s | [vxaccept-fatedier__frp](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189510648) |
| FiloSottile/mkcert | identical | identical | identical | actions | ok / ok / ok | 0m23s | [vxaccept-FiloSottile__mkcert](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190075414) |
| gin-gonic/gin | identical | identical | identical | actions | ok / ok / ok | 1m4s | [vxaccept-gin-gonic__gin](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189257599) |
| github/github-mcp-server | identical | identical | identical | actions | ok / ok / ok | 2m3s | [vxaccept-github__github-mcp-server](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191621417) |
| gitleaks/gitleaks | identical | identical | identical | actions | ok / ok / ok | 0m51s | [vxaccept-gitleaks__gitleaks](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16192255406) |
| glanceapp/glance | identical | identical | identical | actions | ok / ok / ok | 0m38s | [vxaccept-glanceapp__glance](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190342162) |
| go-gitea/gitea | identical | identical | identical | actions | ok / ok / ok | 8m49s | [vxaccept-go-gitea__gitea](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187193090) |
| go-gorm/gorm | identical | identical | identical | actions | ok / ok / ok | 0m49s | [vxaccept-go-gorm__gorm](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189872270) |
| go-playground/validator | identical | identical | identical | actions | ok / ok / ok | 0m25s | [vxaccept-go-playground__validator](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189265228) |
| gofiber/fiber | identical | identical | identical | actions | ok / ok / ok | 1m55s | [vxaccept-gofiber__fiber](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190231620) |
| gogs/gogs | identical | identical | identical | actions | ok / ok / ok | 1m42s | [vxaccept-gogs__gogs](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190990490) |
| goharbor/harbor | known | known | known | actions | ok / ok / ok | 3m1s | [vxaccept-goharbor__harbor](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190998377) |
| gohugoio/hugo | identical | identical | identical | actions | ok / ok / ok | 20m17s | [vxaccept-gohugoio__hugo](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189009427) |
| grafana/k6 | identical | identical | identical | actions | ok / ok / ok | 3m2s | [vxaccept-grafana__k6](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191462693) |
| halfrost/LeetCode-Go | identical | identical | identical | actions | ok / ok / ok | 0m49s | [vxaccept-halfrost__LeetCode-Go](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190712468) |
| harness/harness | identical | identical | identical | actions | ok / ok / ok | 4m16s | [vxaccept-harness__harness](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187748002) |
| hashicorp/consul | identical | identical | identical | actions | ok / ok / ok | 7m19s | [vxaccept-hashicorp__consul](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16192222935) |
| hashicorp/terraform | identical | identical | identical | actions | ok / ok / ok | 4m9s | [vxaccept-hashicorp__terraform](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188293768) |
| hashicorp/vault | identical | identical | identical | actions | ok / ok / ok | 7m38s | [vxaccept-hashicorp__vault](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188910654) |
| helm/helm | identical | identical | identical | actions | ok / ok / ok | 4m11s | [vxaccept-helm__helm](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191688036) |
| iawia002/lux | identical | identical | identical | actions | ok / ok / ok | 0m47s | [vxaccept-iawia002__lux](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190967146) |
| IceWhaleTech/CasaOS | identical | identical | identical | actions | ok / ok / ok | 0m50s | [vxaccept-IceWhaleTech__CasaOS](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188854426) |
| infiniflow/ragflow | identical | identical | identical | actions | ok / ok / ok | 7m5s | [vxaccept-infiniflow__ragflow](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187002029) |
| istio/istio | identical | identical | identical | actions | ok / ok / ok | 10m37s | [vxaccept-istio__istio](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190433277) |
| jesseduffield/lazydocker | identical | identical | identical | actions | ok / ok / ok | 0m38s | [vxaccept-jesseduffield__lazydocker](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187064252) |
| jesseduffield/lazygit | identical | identical | identical | actions | ok / ok / ok | 1m11s | [vxaccept-jesseduffield__lazygit](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189790617) |
| juanfont/headscale | identical | identical | identical | actions | ok / ok / ok | 3m22s | [vxaccept-juanfont__headscale](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190298323) |
| JuliusBrussee/caveman | identical | identical | identical | actions | ok / ok / ok | 1m47s | [vxaccept-JuliusBrussee__caveman](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188437041) |
| junegunn/fzf | identical | identical | identical | actions | ok / ok / ok | 0m18s | [vxaccept-junegunn__fzf](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188503992) |
| k3s-io/k3s | identical | identical | identical | actions | ok / ok / ok | 8m49s | [vxaccept-k3s-io__k3s](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189415649) |
| kubernetes/kubernetes | identical | identical | identical | actions | ok / ok / ok | 17m36s | [vxaccept-kubernetes__kubernetes](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188430309) |
| kubernetes/minikube | identical | identical | identical | actions | ok / ok / ok | 4m21s | [vxaccept-kubernetes__minikube](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191282450) |
| labstack/echo | identical | identical | identical | actions | ok / ok / ok | 0m31s | [vxaccept-labstack__echo](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190442712) |
| MHSanaei/3x-ui | identical | identical | identical | actions | ok / ok / ok | 4m0s | [vxaccept-MHSanaei__3x-ui](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190161019) |
| micro-editor/micro | identical | identical | identical | actions | ok / ok / ok | 0m25s | [vxaccept-micro-editor__micro](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191122007) |
| milvus-io/milvus | identical | identical | identical | actions | ok / ok / ok | 10m35s | [vxaccept-milvus-io__milvus](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16186934236) |
| moby/moby | identical | identical | identical | actions | ok / ok / ok | 4m25s | [vxaccept-moby__moby](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188665949) |
| mudler/LocalAI | known | known | known | actions | crash / crash / crash | 6m15s | [vxaccept-mudler__LocalAI](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187578090) |
| multica-ai/multica | identical | identical | identical | actions | ok / ok / ok | 4m1s | [vxaccept-multica-ai__multica](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187930390) |
| nektos/act | identical | identical | identical | actions | ok / ok / ok | 1m11s | [vxaccept-nektos__act](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190400393) |
| netbirdio/netbird | identical | identical | identical | actions | ok / ok / ok | 7m1s | [vxaccept-netbirdio__netbird](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188985923) |
| netdata/netdata | known | known | known | actions | ok / ok / ok | 4m6s | [vxaccept-netdata__netdata](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16184994724) |
| ollama/ollama | identical | identical | identical | actions | ok / ok / ok | 3m32s | [vxaccept-ollama__ollama](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188467593) |
| opentofu/opentofu | identical | identical | identical | actions | ok / ok / ok | 3m57s | [vxaccept-opentofu__opentofu](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16192171729) |
| photoprism/photoprism | identical | known | known | actions | ok / ok / ok | 3m23s | [vxaccept-photoprism__photoprism](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16186828444) |
| pingcap/tidb | identical | identical | identical | actions | ok / ok / ok | 79m41s | [vxaccept-pingcap__tidb](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16195002569) |
| podman-container-tools/podman | known | known | known | actions | ok / ok / ok | 2m29s | [vxaccept-podman-container-tools__podman](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16192115121) |
| projectdiscovery/nuclei | identical | identical | identical | actions | ok / ok / ok | 6m57s | [vxaccept-projectdiscovery__nuclei](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190344004) |
| prometheus/prometheus | identical | identical | identical | actions | ok / ok / ok | 6m58s | [vxaccept-prometheus__prometheus](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188686752) |
| QuantumNous/new-api | identical | identical | identical | actions | ok / ok / ok | 2m49s | [vxaccept-QuantumNous__new-api](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189992531) |
| rclone/rclone | identical | identical | identical | actions | ok / ok / ok | 3m33s | [vxaccept-rclone__rclone](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189250233) |
| restic/restic | identical | identical | identical | actions | ok / ok / ok | 2m0s | [vxaccept-restic__restic](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190897688) |
| robertkrimen/otto | identical | identical | identical | actions | ok / ok / ok | 0m50s | [vxaccept-robertkrimen__otto](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188139446) |
| router-for-me/CLIProxyAPI | identical | identical | identical | actions | ok / ok / ok | 3m5s | [vxaccept-router-for-me__CLIProxyAPI](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16185208129) |
| SagerNet/sing-box | identical | identical | identical | actions | ok / ok / ok | 3m12s | [vxaccept-SagerNet__sing-box](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189587847) |
| schollz/croc | identical | identical | identical | actions | ok / ok / ok | 2m9s | [vxaccept-schollz__croc](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190366795) |
| seaweedfs/seaweedfs | identical | identical | identical | actions | ok / ok / ok | 6m10s | [vxaccept-seaweedfs__seaweedfs](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187738029) |
| segmentio/kafka-go | identical | identical | identical | actions | ok / ok / ok | 0m47s | [vxaccept-segmentio__kafka-go](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187523252) |
| sipeed/picoclaw | known | known | known | actions | ok / ok / ok | 4m26s | [vxaccept-sipeed__picoclaw](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190538829) |
| spf13/cobra | identical | identical | identical | actions | ok / ok / ok | 0m20s | [vxaccept-spf13__cobra](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190091407) |
| spf13/viper | identical | identical | identical | actions | ok / ok / ok | 0m40s | [vxaccept-spf13__viper](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191322049) |
| syncthing/syncthing | identical | identical | identical | actions | ok / ok / ok | 1m32s | [vxaccept-syncthing__syncthing](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16188861795) |
| tailscale/tailscale | identical | identical | identical | actions | ok / ok / ok | 8m5s | [vxaccept-tailscale__tailscale](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16185654924) |
| Tencent/WeKnora | known | known | known | actions | ok / ok / ok | 7m19s | [vxaccept-Tencent__WeKnora](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16186618943) |
| The-Vibe-Company/quivr | identical | identical | identical | actions | ok / ok / ok | 1m40s | [vxaccept-The-Vibe-Company__quivr](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189113184) |
| TheAlgorithms/Go | identical | identical | identical | actions | ok / ok / ok | 0m17s | [vxaccept-TheAlgorithms__Go](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189445431) |
| traefik/traefik | identical | identical | identical | actions | ok / ok / ok | 16m16s | [vxaccept-traefik__traefik](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16191640362) |
| usememos/memos | identical | identical | identical | actions | ok / ok / ok | 3m5s | [vxaccept-usememos__memos](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189131904) |
| v2fly/v2ray-core | identical | identical | identical | actions | ok / ok / ok | 1m23s | [vxaccept-v2fly__v2ray-core](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190843327) |
| v2ray/v2ray-core | identical | identical | identical | actions | ok / ok / ok | 0m58s | [vxaccept-v2ray__v2ray-core](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190486045) |
| vxcontrol/pentagi | identical | identical | identical | actions | ok / ok / ok | 3m31s | [vxaccept-vxcontrol__pentagi](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190427752) |
| wagoodman/dive | identical | identical | identical | actions | ok / ok / ok | 1m21s | [vxaccept-wagoodman__dive](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189386396) |
| wailsapp/wails | identical | identical | identical | actions | ok / ok / ok | 0m48s | [vxaccept-wailsapp__wails](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190398675) |
| Wei-Shaw/sub2api | identical | identical | identical | actions | ok / ok / ok | 7m29s | [vxaccept-Wei-Shaw__sub2api](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16187660729) |
| XIU2/CloudflareSpeedTest | identical | identical | identical | actions | ok / ok / ok | 0m20s | [vxaccept-XIU2__CloudflareSpeedTest](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189274356) |
| XTLS/Xray-core | identical | identical | identical | actions | ok / ok / ok | 2m14s | [vxaccept-XTLS__Xray-core](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16189147843) |
| yetone/magpie | identical | identical | identical | actions | ok / ok / ok | 1m57s | [vxaccept-yetone__magpie](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16186252822) |
| zeromicro/go-zero | identical | identical | identical | actions | ok / ok / ok | 2m0s | [vxaccept-zeromicro__go-zero](https://github.com/versatile-labs/acceptance/actions/runs/48100708524/artifacts/16190163094) |
