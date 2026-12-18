#!/usr/bin/env bash
set -euo pipefail

INTERVAL="${INTERVAL:-1}"
TARGET="${1:-}"
CORES="$(nproc 2>/dev/null || echo 1)"
CLK_TCK="$(getconf CLK_TCK 2>/dev/null || echo 100)"

find_pid() {
	local target="$1"
	if [[ "$target" =~ ^[0-9]+$ ]]; then
		echo "$target"
		return 0
	fi
	if [[ -n "$target" ]]; then
		pgrep -n -f "$target" || true
		return 0
	fi
	pgrep -n -f "ebiten-jigsaw-puzzle" || true
}

read_cpu_ticks() {
	local pid="$1"
	awk '{print $14 + $15}' "/proc/$pid/stat" 2>/dev/null || return 1
}

read_rss_mb() {
	local pid="$1"
	awk '/VmRSS:/ {printf "%.1f", $2/1024}' "/proc/$pid/status" 2>/dev/null || echo "0.0"
}

read_threads() {
	local pid="$1"
	awk '/Threads:/ {print $2}' "/proc/$pid/status" 2>/dev/null || echo "?"
}

# Reads per-process AMD GPU stats from /proc/$pid/fdinfo/* (deduplicated by drm-client-id).
# Outputs: "<gfx_ns> <vram_kib>"
read_proc_gpu() {
	local pid="$1"
	awk '
		FNR == 1 {
			if (is_amd && cid != "" && !(cid in seen)) {
				seen[cid] = 1
				total_gfx += gfx
				total_vram += vram
			}
			is_amd = 0; cid = ""; gfx = 0; vram = 0
		}
		/^drm-driver:[[:space:]]*amdgpu/ { is_amd = 1 }
		/^drm-client-id:/ { cid = $2 }
		/^drm-engine-gfx:/ { gfx = $2 }
		/^drm-memory-vram:/ { vram = $2 }
		END {
			if (is_amd && cid != "" && !(cid in seen)) {
				total_gfx += gfx
				total_vram += vram
			}
			printf "%.0f %.0f\n", total_gfx, total_vram
		}
	' /proc/"$pid"/fdinfo/* 2>/dev/null || echo "0 0"
}

PID="$(find_pid "$TARGET")"
if [[ -z "$PID" || ! -r "/proc/$PID/stat" ]]; then
	echo "Usage: $0 [pid | process_pattern]" >&2
	echo "Error: Could not find a running process matching '${TARGET:-ebiten-jigsaw-puzzle}'." >&2
	exit 1
fi

CMD="$(tr '\0' ' ' < "/proc/$PID/cmdline" 2>/dev/null || echo "pid $PID")"
echo "Monitoring PID $PID ($CORES cores): $CMD"
echo "GPU source: /proc/$PID/fdinfo (per-process amdgpu)"
echo "Time       CPU(1-core)  CPU(total)   RSS(MB)  Threads   GPU(%)  VRAM(MB)"

samples=0
sum=0
min=""
max=""
gpu_sum=0
gpu_min=""
gpu_max=""
gpu_samples=0

print_summary() {
	if (( samples > 0 )); then
		echo ""
		awk -v s="$sum" -v n="$samples" -v mn="$min" -v mx="$max" \
			'BEGIN {printf "CPU summary (%d samples): avg=%.2f%%  min=%.2f%%  max=%.2f%% (total CPU)\n", n, s/n, mn, mx}'
	fi
	if (( gpu_samples > 0 )); then
		awk -v s="$gpu_sum" -v n="$gpu_samples" -v mn="$gpu_min" -v mx="$gpu_max" \
			'BEGIN {printf "GPU summary (%d samples): avg=%.2f%%  min=%.2f%%  max=%.2f%% (per-process gfx)\n", n, s/n, mn, mx}'
	fi
}
trap print_summary EXIT

prev_ticks="$(read_cpu_ticks "$PID")"
read -r prev_gfx _ < <(read_proc_gpu "$PID")
prev_wall="$(date +%s.%N)"

while sleep "$INTERVAL"; do
	if [[ ! -r "/proc/$PID/stat" ]]; then
		echo "Process $PID exited."
		break
	fi

	cur_ticks="$(read_cpu_ticks "$PID")" || break
	read -r cur_gfx cur_vram_kib < <(read_proc_gpu "$PID")
	cur_wall="$(date +%s.%N)"

	read -r cpu_one cpu_total gpu vram < <(awk \
		-v dt="$((cur_ticks - prev_ticks))" \
		-v dg="$((cur_gfx - prev_gfx))" \
		-v vram_kib="$cur_vram_kib" \
		-v dw="$(awk -v a="$cur_wall" -v b="$prev_wall" 'BEGIN {print a - b}')" \
		-v clk="$CLK_TCK" \
		-v cores="$CORES" \
		'BEGIN {
			if (dw <= 0) { print "0.00 0.00 0.00 0.0"; exit }
			one = (dt / clk) / dw * 100.0
			g = (dg < 0) ? 0 : (dg / (dw * 1e9)) * 100.0
			printf "%.2f %.2f %.2f %.1f\n", one, one / cores, g, vram_kib / 1024.0
		}')

	rss="$(read_rss_mb "$PID")"
	threads="$(read_threads "$PID")"
	printf "%-10s %10s%% %10s%% %9s %8s %7s%% %9s\n" "$(date +%H:%M:%S)" "$cpu_one" "$cpu_total" "$rss" "$threads" "$gpu" "$vram"

	gpu_samples=$((gpu_samples + 1))
	gpu_sum="$(awk -v a="$gpu_sum" -v b="$gpu" 'BEGIN {print a + b}')"
	if [[ -z "$gpu_min" ]]; then
		gpu_min="$gpu"
		gpu_max="$gpu"
	else
		gpu_min="$(awk -v a="$gpu_min" -v b="$gpu" 'BEGIN {print (b < a) ? b : a}')"
		gpu_max="$(awk -v a="$gpu_max" -v b="$gpu" 'BEGIN {print (b > a) ? b : a}')"
	fi

	prev_gfx="$cur_gfx"

	samples=$((samples + 1))
	sum="$(awk -v a="$sum" -v b="$cpu_total" 'BEGIN {print a + b}')"
	if [[ -z "$min" ]]; then
		min="$cpu_total"
		max="$cpu_total"
	else
		min="$(awk -v a="$min" -v b="$cpu_total" 'BEGIN {print (b < a) ? b : a}')"
		max="$(awk -v a="$max" -v b="$cpu_total" 'BEGIN {print (b > a) ? b : a}')"
	fi

	prev_ticks="$cur_ticks"
	prev_wall="$cur_wall"
done
