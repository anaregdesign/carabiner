#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
python3 scripts/glossary.py
cd formal
if grep -Enw 'sorry|sorryAx|admit|axiom|native_decide|unsafe' -- *.lean; then
  exit 1
fi
lake build
lake env leanchecker Host
lake env lean -DwarningAsError=true Verify.lean
lake env lean -DwarningAsError=true --run Trace.lean | diff -u ../internal/host/testdata/traces.txt -
lake env lean -DwarningAsError=true --run Declarations.lean | diff -u ../internal/host/testdata/declarations.txt -
lake env lean -DwarningAsError=true --run Handoff.lean | diff -u ../internal/host/testdata/handoff.txt -
lake env lean -DwarningAsError=true --run Receiver.lean | diff -u ../internal/host/testdata/receiver.txt -
lake env lean -DwarningAsError=true --run Scale.lean | diff -u ../internal/host/testdata/scale.txt -
