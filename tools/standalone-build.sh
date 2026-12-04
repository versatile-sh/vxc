#!/usr/bin/env bash
# standalone-build.sh   every module of go.work builds and vets outside the workspace, as a consumer of the tagged module does
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
base=github.com/versatile-sh/vxc
fake=v0.0.0-standalone
mods=$(sed -n '/^use (/,/^)/p' go.work | grep -oE '\./[^ ]+' | sed 's#^\./##')
alt=$(echo $mods | tr ' ' '|')
upstream=${STANDALONE_UPSTREAM:-$(go env GOPROXY)}
cache=$(go env GOMODCACHE)/cache/download
scratch=$(mktemp -d)
trap 'chmod -R u+w "$scratch"; rm -rf "$scratch"' EXIT
mkdir "$scratch/tree" "$scratch/proxy" "$scratch/gosum"

git ls-files -z --cached --others --exclude-standard -- LICENSE $mods | tar --null --ignore-failed-read -T - -cf - 2>/dev/null | tar -xf - -C "$scratch/tree"

cp tools/release/gosum.go "$scratch/gosum/main.go"
printf 'module gosum\n\ngo 1.27.3\n\nrequire golang.org/x/mod v0.43.0\n' >"$scratch/gosum/go.mod"
(cd "$scratch/gosum" && GOWORK=off GOFLAGS=-mod=mod GOPROXY=$upstream GOPRIVATE= GOSUMDB=off go build -o gosum .)

for m in $mods; do
  f=$scratch/tree/$m/go.mod
  sed -i -E "s#^(\t|require )($base/($alt)) v[0-9][^ ]*#\1\2 $fake#" "$f"
  sed -i -E "\#^replace $base/#d;\#^\t$base/[a-z/]+ (v[^ ]+ )?=>#d" "$f"
  [[ ! -f $scratch/tree/$m/go.sum ]] || sed -i -E "\#^$base/($alt) v#d" "$scratch/tree/$m/go.sum"
done
for m in $mods; do
  [[ $m == cmd/* ]] || "$scratch/gosum/gosum" "$base/$m" "$fake" "$scratch/tree/$m" "$scratch/tree" "$scratch/proxy" >>"$scratch/sums"
done
for m in $mods; do
  touch "$scratch/tree/$m/go.sum"
  cat "$scratch/sums" >>"$scratch/tree/$m/go.sum"
  LC_ALL=C sort -u -o "$scratch/tree/$m/go.sum" "$scratch/tree/$m/go.sum"
done

export GOWORK=off GOFLAGS=-modcacherw\ -mod=mod GOPRIVATE= GONOSUMDB= GOSUMDB=off GOMODCACHE=$scratch/mod
export GOPROXY=file://$scratch/proxy,file://$cache,$upstream
fail=0
for m in $mods; do
  (cd "$scratch/tree/$m" && go build ./... && go vet ./...) || { echo "standalone-build: $m does not build or vet outside the workspace (GOWORK=off go build ./... && go vet ./...)" >&2; fail=1; }
done
mkdir "$scratch/bin"
for m in $mods; do
  [[ $m == cmd/* ]] && continue
  for c in $(cd "$scratch/tree/$m" && go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./... | grep -v /testdata/); do
    (cd "$scratch" && GOFLAGS=-modcacherw GOBIN=$scratch/bin go install "$c@$fake") || { echo "standalone-build: go install $c@version fails" >&2; fail=1; }
  done
done
exit $fail
