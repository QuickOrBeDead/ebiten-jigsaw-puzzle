#!/usr/bin/env bash
set -euo pipefail

# Performance regression test for ebiten-jigsaw-puzzle.
# Builds and launches the game, waits for startup/idle settling, samples
# CPU/GPU/RSS/VRAM via /proc, and fails if averages or peaks exceed thresholds.

WARMUP_SEC="${WARMUP_SEC:-1}"
SAMPLES="${SAMPLES:-20}"
INTERVAL="${INTERVAL:-1}"

MAX_AVG_CPU="${MAX_AVG_CPU:-3.00}"
MAX_PEAK_CPU="${MAX_PEAK_CPU:-10.00}"
MAX_AVG_GPU="${MAX_AVG_GPU:-5.00}"
MAX_PEAK_GPU="${MAX_PEAK_GPU:-15.00}"
MAX_RSS_MB="${MAX_RSS_MB:-450.0}"

CORES="$(nproc 2>/dev/null || echo 1)"
CLK_TCK="$(getconf CLK_TCK 2>/dev/null || echo 100)"

BIN_PATH="$(mktemp /tmp/ebiten-jigsaw-perf.XXXXXX)"
LOG_PATH="$(mktemp /tmp/ebiten-jigsaw-perf-log.XXXXXX)"
GAME_PID=""

cleanup() {
	if [[ -n "$GAME_PID" ]] && kill -0 "$GAME_PID" 2>/dev/null; then
		kill "$GAME_PID" 2>/dev/null || true
		wait "$GAME_PID" 2>/dev/null || true
	fi
	rm -f "$BIN_PATH" "$LOG_PATH"
}
trap cleanup EXIT

read_cpu_ticks() {
	awk '{print $14 + $15}' "/proc/$1/stat" 2>/dev/null || return 1
}

read_rss_mb() {
	awk '/VmRSS:/ {printf "%.1f", $2/1024}' "/proc/$1/status" 2>/dev/null || echo "0.0"
}

read_proc_gpu() {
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
	' /proc/"$1"/fdinfo/* 2>/dev/null || echo "0 0"
}

echo "Building binary..."
go build -o "$BIN_PATH" .

echo "Starting game with autopilot (JIGSAW_PERF_PLAY=1 JIGSAW_PERF_COMPLETE=1, warmup=${WARMUP_SEC}s, samples=${SAMPLES}, interval=${INTERVAL}s)..."
JIGSAW_PERF_PLAY=1 JIGSAW_PERF_COMPLETE="${JIGSAW_PERF_COMPLETE:-1}" "$BIN_PATH" >"$LOG_PATH" 2>&1 &
GAME_PID=$!

sleep "$WARMUP_SEC"
if ! kill -0 "$GAME_PID" 2>/dev/null; then
	echo "ERROR: Game exited prematurely during warmup (check DISPLAY/Wayland)." >&2
	exit 1
fi

prev_ticks="$(read_cpu_ticks "$GAME_PID")"
read -r prev_gfx _ < <(read_proc_gpu "$GAME_PID")
prev_wall="$(date +%s.%N)"

samples=0
cpu_sum=0; cpu_min=""; cpu_max=""
gpu_sum=0; gpu_min=""; gpu_max=""
rss_max="0.0"

echo "Time       CPU(total)   GPU(%)   RSS(MB)  VRAM(MB)"
for ((i = 1; i <= SAMPLES; i++)); do
	sleep "$INTERVAL"
	if ! kill -0 "$GAME_PID" 2>/dev/null; then
		echo "ERROR: Game exited during sampling." >&2
		exit 1
	fi

	cur_ticks="$(read_cpu_ticks "$GAME_PID")"
	read -r cur_gfx cur_vram_kib < <(read_proc_gpu "$GAME_PID")
	cur_wall="$(date +%s.%N)"

	read -r cpu_total gpu vram < <(awk \
		-v dt="$((cur_ticks - prev_ticks))" \
		-v dg="$((cur_gfx - prev_gfx))" \
		-v vram_kib="$cur_vram_kib" \
		-v dw="$(awk -v a="$cur_wall" -v b="$prev_wall" 'BEGIN {print a - b}')" \
		-v clk="$CLK_TCK" \
		-v cores="$CORES" \
		'BEGIN {
			if (dw <= 0) { print "0.00 0.00 0.0"; exit }
			one = (dt / clk) / dw * 100.0
			g = (dg < 0) ? 0 : (dg / (dw * 1e9)) * 100.0
			printf "%.2f %.2f %.1f\n", one / cores, g, vram_kib / 1024.0
		}')

	rss="$(read_rss_mb "$GAME_PID")"
	printf "%-10s %10s%% %7s%% %9s %9s\n" "$(date +%H:%M:%S)" "$cpu_total" "$gpu" "$rss" "$vram"

	samples=$((samples + 1))
	cpu_sum="$(awk -v a="$cpu_sum" -v b="$cpu_total" 'BEGIN {print a + b}')"
	gpu_sum="$(awk -v a="$gpu_sum" -v b="$gpu" 'BEGIN {print a + b}')"
	rss_max="$(awk -v a="$rss_max" -v b="$rss" 'BEGIN {print (b > a) ? b : a}')"

	if [[ -z "$cpu_min" ]]; then
		cpu_min="$cpu_total"; cpu_max="$cpu_total"
		gpu_min="$gpu"; gpu_max="$gpu"
	else
		cpu_min="$(awk -v a="$cpu_min" -v b="$cpu_total" 'BEGIN {print (b < a) ? b : a}')"
		cpu_max="$(awk -v a="$cpu_max" -v b="$cpu_total" 'BEGIN {print (b > a) ? b : a}')"
		gpu_min="$(awk -v a="$gpu_min" -v b="$gpu" 'BEGIN {print (b < a) ? b : a}')"
		gpu_max="$(awk -v a="$gpu_max" -v b="$gpu" 'BEGIN {print (b > a) ? b : a}')"
	fi

	prev_ticks="$cur_ticks"
	prev_gfx="$cur_gfx"
	prev_wall="$cur_wall"
done

cpu_avg="$(awk -v s="$cpu_sum" -v n="$samples" 'BEGIN {printf "%.2f", s / n}')"
gpu_avg="$(awk -v s="$gpu_sum" -v n="$samples" 'BEGIN {printf "%.2f", s / n}')"

echo ""
echo "CPU summary (${samples} samples): avg=${cpu_avg}%  min=${cpu_min}%  max=${cpu_max}%  (thresholds: avg<=${MAX_AVG_CPU}%, max<=${MAX_PEAK_CPU}%)"
echo "GPU summary (${samples} samples): avg=${gpu_avg}%  min=${gpu_min}%  max=${gpu_max}%  (thresholds: avg<=${MAX_AVG_GPU}%, max<=${MAX_PEAK_GPU}%)"
echo "RSS peak: ${rss_max} MB (threshold: <=${MAX_RSS_MB} MB)"
echo ""
echo "Autopilot events:"
grep "perf_play:" "$LOG_PATH" || true

failed=0
check_le() {
	local name="$1" val="$2" limit="$3"
	if awk -v v="$val" -v l="$limit" 'BEGIN {exit !(v > l)}'; then
		echo "FAIL: ${name} (${val}) exceeded threshold (${limit})" >&2
		failed=1
	fi
}

check_le "CPU avg" "$cpu_avg" "$MAX_AVG_CPU"
check_le "CPU max" "$cpu_max" "$MAX_PEAK_CPU"
check_le "GPU avg" "$gpu_avg" "$MAX_AVG_GPU"
check_le "GPU max" "$gpu_max" "$MAX_PEAK_GPU"
check_le "RSS peak" "$rss_max" "$MAX_RSS_MB"

if (( failed )); then
	exit 1
fi
echo "PASS: All performance thresholds satisfied."
