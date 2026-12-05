#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
dest=$here/../kit/golangcisettings/internal/upstream
to=github.com/versatile-sh/vxc/kit/golangcisettings/internal/upstream
"$here/vendor-module.sh" tools/vendor-mapstructure.sh github.com/mitchellh/mapstructure v1.5.0 "$dest/mitchellh/mapstructure" "." "github.com/mitchellh/mapstructure=$to/mitchellh/mapstructure"
"$here/vendor-module.sh" tools/vendor-mapstructure.sh github.com/go-viper/mapstructure/v2 v2.5.0 "$dest/go-viper/mapstructure" ". internal/errors" "github.com/go-viper/mapstructure/v2=$to/go-viper/mapstructure"
patch -s -d "$dest/mitchellh/mapstructure" -p1 < "$here/mapstructure-no-net.patch"
echo "patched mitchellh/mapstructure with mapstructure-no-net.patch"
patch -s -d "$dest/go-viper/mapstructure" -p1 < "$here/go-viper-mapstructure-no-net.patch"
echo "patched go-viper/mapstructure with go-viper-mapstructure-no-net.patch"
