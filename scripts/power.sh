#!/usr/bin/env bash
# Measures how much CPU + GPU power vicus adds, terminal emulator included
# (macOS, powermetrics, needs sudo).
#
#   scripts/power.sh [--minutes N] [--settle S] [--bin PATH] [-- vicus flags]
#   mise run power -- --minutes 3 -- --weather rain --time 23:00
#   mise run power -- --bin "$(command -v vicus)" -- --time 23:00
#
# Without --bin it builds bin/vicus from the working tree; with it, it runs
# that binary as is, such as the one a release installed.
#
# Runs in the terminal it is started from: N minutes idle (baseline), then
# vicus takes over this window for S + N seconds and is stopped. Keep the
# machine idle and this window visible, same apps in both phases. Results go
# to power/ (gitignored).
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
minutes=5
settle=20
bin=
args=()

while (($#)); do
  case $1 in
    --minutes) minutes=$2; shift 2 ;;
    --settle) settle=$2; shift 2 ;;
    --bin) bin=$2; shift 2 ;;
    --) shift; args=("$@"); break ;;
    *) echo "power: unknown option $1" >&2; exit 1 ;;
  esac
done

# average prints the sample count and the mean CPU and GPU power of count
# samples after the first ones in a powermetrics log.
average() {
  local log=$1 first=$2 count=$3
  awk -v first="$first" -v count="$count" '
    /Sampled system activity/ {
      n++; in_range = (n > first && n <= first + count); seen_cpu = 0; seen_gpu = 0
    }
    /^CPU Power:/ && in_range && !seen_cpu { cpu += $3; k++; seen_cpu = 1 }
    /^GPU Power:/ && in_range && !seen_gpu { gpu += $3; seen_gpu = 1 }
    END {
      if (k == 0) { print 0, 0, 0; exit }
      printf "%d %.0f %.0f\n", k, cpu / k, gpu / k
    }' "$log"
}

if [ -z "$bin" ]; then
  go build -trimpath -o bin/vicus ./cmd/vicus
  bin=bin/vicus
fi
[ -x "$bin" ] || { echo "power: $bin is not an executable" >&2; exit 1; }
version=$("$bin" --version 2>&1 | head -1)
phase=$((minutes * 60))
total=$((phase + settle + phase))
stamp=$(date +%Y%m%d-%H%M%S)
mkdir -p power
log="power/powermetrics-$stamp.txt"

echo "power: ${minutes} min baseline, then vicus for ${settle} s + ${minutes} min in this window"
sudo -v
# shellcheck disable=SC2024
sudo powermetrics -s cpu_power,gpu_power -i 1000 -n "$total" >"$log" 2>&1 &
pm=$!
vicus=
cleanup() {
  if [ -n "$vicus" ]; then kill "$vicus" 2>/dev/null || true; fi
  sudo kill "$pm" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

echo "power: baseline, keep the machine idle..."
sleep "$phase"
# A background job of a script gets /dev/null as stdin: hand it the terminal.
"$bin" ${args[@]+"${args[@]}"} </dev/tty &
vicus=$!
sleep "$((settle + phase))"
kill "$vicus" 2>/dev/null || true # vicus restores the terminal on SIGTERM
wait "$vicus" 2>/dev/null || true
vicus=
wait "$pm" || true
trap - EXIT INT TERM

read -r bn bcpu bgpu <<<"$(average "$log" 0 "$phase")"
read -r ln lcpu lgpu <<<"$(average "$log" $((phase + settle)) 1000000000)"
d=$(((lcpu + lgpu) - (bcpu + bgpu)))
{
  echo "date: $stamp, terminal: ${TERM_PROGRAM:-unknown}, binary: $bin ($version), flags: ${args[*]:-(defaults)}"
  echo "power source: $(pmset -g batt | head -1 | sed "s/.*'\(.*\)'.*/\1/")"
  printf '%-9s %8s %8s %8s\n' "" samples "CPU mW" "GPU mW"
  printf '%-9s %8d %8d %8d\n' baseline "$bn" "$bcpu" "$bgpu"
  printf '%-9s %8d %8d %8d\n' vicus "$ln" "$lcpu" "$lgpu"
  echo "vicus adds $d mW (budget: 300)"
} | tee "power/summary-$stamp.txt"
