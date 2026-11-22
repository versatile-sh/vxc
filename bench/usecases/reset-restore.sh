#!/bin/bash
rm -rf "$GOCACHE" "$GOLANGCI_LINT_CACHE"
cp -a "$SNAP_GO" "$GOCACHE"
cp -a "$SNAP_GL" "$GOLANGCI_LINT_CACHE"
