#!/bin/sh
set -eu

label="${1:-Snapshot}"
locust_url="${LOCUST_URL:-http://localhost:8089}"
repo_root="$(cd "$(dirname "$0")/.." && pwd)"
out_file="$repo_root/SNAPSHOTS.md"

locust_json="$(curl -fsS --max-time 2 "$locust_url/stats/requests" 2>/dev/null || true)"

{
  echo ""
  echo "## $(date '+%Y-%m-%d %H:%M') — $label"
  echo ""
  echo "### Locust Stats"
  echo ""
  if [ -n "$locust_json" ]; then
    printf '%s' "$locust_json" | python3 -c '
import json, sys

data = json.load(sys.stdin)
users = data.get("user_count", 0)
total_rps = data.get("total_rps", 0.0)
fail_ratio = data.get("fail_ratio", 0.0) * 100

print(f"**Users:** {users} | **Total RPS:** {total_rps:.1f} | **Fail Ratio:** {fail_ratio:.2f}%\n")
print("| Method | Endpoint | Requests | Failures | RPS | Avg (ms) | p95 (ms) | p99 (ms) |")
print("| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |")
for row in data.get("stats", []):
    method = row.get("method") or "-"
    name = row.get("name") or "-"
    reqs = row.get("num_requests", 0)
    fails = row.get("num_failures", 0)
    rps = row.get("current_rps", 0.0)
    avg = row.get("avg_response_time", 0.0)
    p95 = row.get("ninety_fifth_response_time", 0)
    p99 = row.get("ninety_ninth_response_time", 0)
    print(f"| {method} | `{name}` | {reqs} | {fails} | {rps:.1f} | {avg:.1f} | {p95} | {p99} |")
'
  else
    echo "_Locust not reachable at $locust_url._"
  fi

  echo ""
  echo "### Docker Stats"
  echo ""
  echo "| Container | CPU % | Mem Usage / Limit | Mem % | Net I/O | Block I/O | PIDS |"
  echo "| :--- | :--- | :--- | :--- | :--- | :--- | :--- |"
  docker stats --no-stream --format '| `{{.Name}}` | {{.CPUPerc}} | {{.MemUsage}} | {{.MemPerc}} | {{.NetIO}} | {{.BlockIO}} | {{.PIDs}} |'
} >> "$out_file"

echo "Saved snapshot to $out_file"
