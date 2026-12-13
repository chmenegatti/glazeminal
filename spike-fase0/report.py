#!/usr/bin/env python3
"""Resume results.jsonl em tabelas Markdown (mediana quando há repetições)."""
import json
import statistics
import sys
from collections import defaultdict

rows = [json.loads(l) for l in open(sys.argv[1] if len(sys.argv) > 1 else "results.jsonl") if l.strip()]
groups = defaultdict(list)
for r in rows:
    groups[(r["bench"], r.get("gtk", "-"), r["mode"], r.get("transport", "-"))].append(r)


def med(rs, k):
    v = [r[k] for r in rs if isinstance(r.get(k), (int, float))]
    if not v:
        return "—"
    m = statistics.median(v)
    return f"{m:.1f}" if isinstance(m, float) and m % 1 else f"{m:g}"


def table(bench, cols):
    keys = sorted(k for k in groups if k[0] == bench)
    if not keys:
        return
    print(f"\n### {bench}\n")
    print("| gtk | modo | transporte | " + " | ".join(h for h, _ in cols) + " |")
    print("|" + "---|" * (3 + len(cols)))
    for k in keys:
        rs = groups[k]
        print(f"| {k[1]} | {k[2]} | {k[3]} | " + " | ".join(med(rs, c) for _, c in cols) + " |")


table("latency", [
    ("ponte p50 ms", "lat_recv_p50"), ("ponte p99", "lat_recv_p99"),
    ("desenho p50", "lat_draw_p50"), ("desenho p99", "lat_draw_p99"),
    ("tela p50", "lat_paint_p50"), ("tela p99", "lat_paint_p99"),
    ("perdidas", "lost"),
])
table("flood", [
    ("cat 100MB ms", "drain_ms"), ("até a tela final ms", "done_ms"),
    ("CPU s", "cpu_s"), ("frames desenhados", "frames_drawn"),
    ("rAF p99 ms", "raf_p99"), ("rAF máx ms", "raf_max"), (">50ms", "raf_over_50ms"),
    ("PSS MB", "pss_mb"),
])
table("idle", [("CPU ocioso %", "idle_cpu_pct"), ("PSS MB", "pss_mb")])
