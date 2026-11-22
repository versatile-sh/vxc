#!/bin/bash
out=$1; shift
"$@" > "$out" 2>&1
