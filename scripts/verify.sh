#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
python3 scripts/glossary.py
cd formal
# List the audited modules, their checker, and every executable trace runner.
# A new source must either join the audit or be classified here as a runner.
expected=(Host Chart Verify Probes Trace Declarations Handoff Receiver Roles Scale ChartTrace)
find . -name .lake -prune -o -name '*.lean' -print | LC_ALL=C sort |
  diff -u <(printf './%s.lean\n' "${expected[@]}" | LC_ALL=C sort) -
if grep -Enw 'sorry|sorryAx|admit|axiom|native_decide|unsafe' -- *.lean; then
  exit 1
fi
lake build
lake env leanchecker Host
lake env leanchecker Chart
lake env lean -DwarningAsError=true Verify.lean
lake env lean -DwarningAsError=true --run Probes.lean | diff -u ../internal/host/testdata/probes.txt -
lake env lean -DwarningAsError=true --run Trace.lean | diff -u ../internal/host/testdata/traces.txt -
lake env lean -DwarningAsError=true --run Declarations.lean | diff -u ../internal/host/testdata/declarations.txt -
lake env lean -DwarningAsError=true --run Handoff.lean | diff -u ../internal/host/testdata/handoff.txt -
lake env lean -DwarningAsError=true --run Receiver.lean | diff -u ../internal/host/testdata/receiver.txt -
lake env lean -DwarningAsError=true --run Roles.lean | diff -u ../internal/host/testdata/roles.txt -
lake env lean -DwarningAsError=true --run Scale.lean | diff -u ../internal/host/testdata/scale.txt -
# CI compares the output directly with Helm, without a cached fixture.
lake env lean -DwarningAsError=true ChartTrace.lean
