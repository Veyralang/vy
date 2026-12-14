#!/usr/bin/env python3
"""Reproducible cross-language benchmark & regression runner for Veyra."""

import argparse
import json
import os
import platform
import shutil
import statistics
import subprocess
import sys
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
VEYRA_BIN = ROOT / "bin" / "veyra"
RESULTS_DIR = ROOT / "benchmarks" / "results"

BENCHMARKS = [
    {
        "name": "int_sum",
        "args": ["100000000"],
        "expected": "4999999950000000",
        "runs": 5,
    },
    {
        "name": "recursion",
        "args": ["38"],
        "expected": "39088169",
        "runs": 5,
    },
    {
        "name": "array_sum",
        "args": ["1000000"],
        "expected": "479990550",
        "runs": 5,
    },
    {
        "name": "sorting",
        "args": ["100000"],
        "expected": "49842603",
        "runs": 5,
    },
    {
        "name": "string_proc",
        "args": ["100000"],
        "expected": "1588890",
        "runs": 5,
    },
    {
        "name": "json_parse",
        "args": ["100000"],
        "expected": "600000",
        "runs": 5,
    },
    {
        "name": "file_io",
        "args": ["20"],
        "expected": "655360",
        "runs": 5,
    },
    {
        "name": "startup",
        "args": [],
        "expected": "ok",
        "runs": 10,
    },
]


def get_system_info():
    info = {
        "os": platform.platform(),
        "arch": platform.machine(),
        "python": platform.python_version(),
        "cpu": "unknown",
    }
    try:
        with open("/proc/cpuinfo", "r", encoding="utf-8") as f:
            for line in f:
                if line.startswith("model name"):
                    info["cpu"] = line.split(":", 1)[1].strip()
                    break
    except OSError:
        pass
    for tool, flag in [("gcc", "--version"), ("g++", "--version"), ("go", "version")]:
        if shutil.which(tool):
            out = subprocess.check_output([tool, flag], text=True, stderr=subprocess.STDOUT)
            info[tool] = out.splitlines()[0].strip()
    if VEYRA_BIN.exists():
        out = subprocess.check_output([str(VEYRA_BIN), "--version"], text=True)
        info["veyra"] = out.strip()
    return info


def compile_and_time(lang, src_path, out_bin, opt_level="O3"):
    t0 = time.perf_counter()
    if lang == "veyra":
        cmd = [str(VEYRA_BIN), "build", f"-{opt_level}", str(src_path), "-o", str(out_bin)]
    elif lang == "c":
        cmd = ["gcc", "-std=c11", f"-{opt_level}", "-DNDEBUG", str(src_path), "-o", str(out_bin)]
    elif lang == "cpp":
        cmd = ["g++", "-std=c++17", f"-{opt_level}", "-DNDEBUG", str(src_path), "-o", str(out_bin)]
    elif lang == "go":
        cmd = ["go", "build", "-o", str(out_bin), str(src_path)]
    else:
        return 0.0, 0
    res = subprocess.run(cmd, cwd=str(ROOT), capture_output=True, text=True)
    dt_ms = (time.perf_counter() - t0) * 1000.0
    if res.returncode != 0:
        raise RuntimeError(f"{lang} compile failed for {src_path}:\n{res.stderr}\n{res.stdout}")
    size_bytes = out_bin.stat().st_size if out_bin.exists() else 0
    return dt_ms, size_bytes


def run_benchmark(cmd, expected, runs):
    # Warmup
    w = subprocess.run(cmd, cwd=str(ROOT), capture_output=True, text=True)
    if w.returncode != 0:
        raise RuntimeError(f"warmup failed: {cmd}\n{w.stderr}")
    actual = w.stdout.strip()
    if actual != expected:
        raise AssertionError(f"checksum mismatch for {cmd}: expected {expected!r}, got {actual!r}")

    times_ms = []
    for _ in range(runs):
        t0 = time.perf_counter()
        r = subprocess.run(cmd, cwd=str(ROOT), capture_output=True, text=True)
        dt_ms = (time.perf_counter() - t0) * 1000.0
        if r.returncode != 0:
            raise RuntimeError(f"run failed: {cmd}\n{r.stderr}")
        if r.stdout.strip() != expected:
            raise AssertionError(f"checksum mismatch: expected {expected!r}, got {r.stdout.strip()!r}")
        times_ms.append(dt_ms)

    return {
        "min_ms": round(min(times_ms), 3),
        "median_ms": round(statistics.median(times_ms), 3),
        "max_ms": round(max(times_ms), 3),
        "runs": runs,
    }


def main():
    parser = argparse.ArgumentParser(description="Veyra Cross-Language Benchmark Runner")
    parser.add_argument("--opt", default="O3", choices=["O0", "O1", "O2", "O3", "Os"], help="Veyra optimization level")
    parser.add_argument("--quick", action="store_true", help="Run fewer iterations for quick verification")
    parser.add_argument("--veyra-only", action="store_true", help="Only run Veyra benchmarks")
    parser.add_argument("--save-baseline", action="store_true", help="Save results as benchmarks/results/baseline.json")
    parser.add_argument("--check-regression", action="store_true", help="Check against baseline.json")
    parser.add_argument("--threshold", type=float, default=0.35, help="Max allowed slowdown ratio vs baseline")
    args = parser.parse_args()

    if not VEYRA_BIN.exists():
        print("error: bin/veyra not found; run 'make build' first", file=sys.stderr)
        return 1

    RESULTS_DIR.mkdir(parents=True, exist_ok=True)
    sys_info = get_system_info()
    report = {
        "system": sys_info,
        "veyra_opt": f"-{args.opt}",
        "benchmarks": {},
    }

    langs = [("veyra", ROOT / "benchmarks" / "vy", ".vy")]
    if not args.veyra_only:
        if shutil.which("gcc"):
            langs.append(("c", ROOT / "benchmarks" / "c", ".c"))
        if shutil.which("g++"):
            langs.append(("cpp", ROOT / "benchmarks" / "cpp", ".cpp"))
        if shutil.which("go"):
            langs.append(("go", ROOT / "benchmarks" / "go", ".go"))
        if shutil.which("python3"):
            langs.append(("python", ROOT / "benchmarks" / "py", ".py"))

    with tempfile.TemporaryDirectory(prefix="veyra-bench-") as tmpdir:
        tmp = Path(tmpdir)
        print(f"Veyra Benchmark Suite (opt=-{args.opt}, cpu={sys_info['cpu']})")
        print(f"{'Benchmark':<14} {'Lang':<8} {'Median(ms)':>11} {'Min(ms)':>10} {'Max(ms)':>10} {'Compile(ms)':>12} {'Size(KB)':>9}")
        print("-" * 80)

        for b in BENCHMARKS:
            bname = b["name"]
            runs = 2 if args.quick else b["runs"]
            b_args = b["args"]
            if args.quick and bname == "int_sum":
                # Still verify 100M in full mode; in quick mode run 10M with adjusted checksum
                b_args = ["10000000"]
                expected = "49999995000000"
            else:
                expected = b["expected"]

            report["benchmarks"][bname] = {}
            for lang, folder, ext in langs:
                src = folder / f"{bname}{ext}"
                if not src.exists():
                    continue
                if lang == "python":
                    compile_ms, size_bytes = 0.0, src.stat().st_size
                    cmd = ["python3", str(src)] + b_args
                else:
                    out_bin = tmp / f"{bname}_{lang}"
                    compile_ms, size_bytes = compile_and_time(lang, src, out_bin, args.opt if lang == "veyra" else "O3")
                    cmd = [str(out_bin)] + b_args

                stats = run_benchmark(cmd, expected, runs)
                stats["compile_ms"] = round(compile_ms, 2)
                stats["binary_bytes"] = size_bytes
                report["benchmarks"][bname][lang] = stats

                print(f"{bname:<14} {lang:<8} {stats['median_ms']:>11.3f} {stats['min_ms']:>10.3f} {stats['max_ms']:>10.3f} {stats['compile_ms']:>12.2f} {size_bytes/1024.0:>9.1f}")

    latest_path = RESULTS_DIR / "latest.json"
    with open(latest_path, "w", encoding="utf-8") as f:
        json.dump(report, f, indent=2)
    print(f"\nSaved report to {latest_path}")

    if args.save_baseline:
        baseline_path = RESULTS_DIR / "baseline.json"
        with open(baseline_path, "w", encoding="utf-8") as f:
            json.dump(report, f, indent=2)
        print(f"Saved baseline to {baseline_path}")

    if args.check_regression:
        baseline_path = RESULTS_DIR / "baseline.json"
        if not baseline_path.exists():
            print("warning: no baseline.json found; skipping regression check")
            return 0
        with open(baseline_path, "r", encoding="utf-8") as f:
            baseline = json.load(f)
        regressions = []
        for bname, langs_data in report["benchmarks"].items():
            cur = langs_data.get("veyra")
            prev = baseline.get("benchmarks", {}).get(bname, {}).get("veyra")
            if not cur or not prev:
                continue
            if prev["median_ms"] > 1.0:
                ratio = (cur["median_ms"] - prev["median_ms"]) / prev["median_ms"]
                if ratio > args.threshold:
                    regressions.append((bname, prev["median_ms"], cur["median_ms"], ratio))
        if regressions:
            for bname, p_ms, c_ms, ratio in regressions:
                print(f"REGRESSION: {bname}: {p_ms:.3f}ms -> {c_ms:.3f}ms (+{ratio*100:.1f}%)", file=sys.stderr)
            return 1
        print("Regression check: OK")

    return 0


if __name__ == "__main__":
    sys.exit(main())
