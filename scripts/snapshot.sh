#!/bin/sh
set -eu

label="${1:-Snapshot}"
repo_root="$(cd "$(dirname "$0")/.." && pwd)"
out_file="$repo_root/SNAPSHOTS.md"

{
  echo ""
  echo "## $(date '+%Y-%m-%d %H:%M') — $label"
  echo ""
  echo "| Container | CPU % | Mem Usage / Limit | Mem % | Net I/O | Block I/O | PIDS |"
  echo "| :--- | :--- | :--- | :--- | :--- | :--- | :--- |"
  docker stats --no-stream --format '| `{{.Name}}` | {{.CPUPerc}} | {{.MemUsage}} | {{.MemPerc}} | {{.NetIO}} | {{.BlockIO}} | {{.PIDs}} |'
} >> "$out_file"

echo "Saved snapshot to $out_file"
