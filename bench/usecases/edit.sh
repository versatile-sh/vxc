#!/bin/bash
for f in "$@"; do printf '\n// usecase edit %s\n' "$(date +%s%N)" >> "$f"; done
