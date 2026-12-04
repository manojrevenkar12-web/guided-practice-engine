"""A/B assignment and analysis. Assignment is the engine's FNV-1a hash, so the lab and the service agree on arms.
Analysis: difference in means with Welch's interval, CUPED variance reduction on a pre-period covariate, and the sample
size needed to detect a given lift."""
from __future__ import annotations

import math

import numpy as np
from scipy import stats

FNV_OFFSET, FNV_PRIME = 0xcbf29ce484222325, 0x100000001b3


def bucket(exp: str, unit: str) -> int:
    h = FNV_OFFSET
    for b in f"{exp}:{unit}".encode():
        h ^= b
        h = (h * FNV_PRIME) & 0xFFFFFFFFFFFFFFFF
    return h % 10000


def assign(exp: str, unit: str, arms: list[tuple[str, float]]) -> str:
    total = sum(w for _, w in arms)
    b = bucket(exp, unit) / 10000 * total
    acc = 0.0
    for name, w in arms:
        acc += w
        if b < acc:
            return name
    return arms[-1][0]


def cuped(y: np.ndarray, x: np.ndarray) -> np.ndarray:
    """y - theta (x - mean x), theta = cov(x, y) / var(x), pooled over both arms."""
    vx = np.var(x)
    if vx == 0:
        return y
    theta = np.cov(x, y, ddof=0)[0, 1] / vx
    return y - theta * (x - x.mean())


def compare(y_t: np.ndarray, y_c: np.ndarray, x_t: np.ndarray | None = None, x_c: np.ndarray | None = None) -> dict:
    if x_t is not None and x_c is not None:
        adj = cuped(np.concatenate([y_t, y_c]), np.concatenate([x_t, x_c]))
        a, b = adj[: len(y_t)], adj[len(y_t):]
    else:
        a, b = y_t, y_c
    diff = a.mean() - b.mean()
    se = math.sqrt(a.var(ddof=1) / len(a) + b.var(ddof=1) / len(b))
    t = diff / se if se > 0 else 0.0
    dof = len(a) + len(b) - 2
    p = 2 * (1 - stats.t.cdf(abs(t), dof))
    q = stats.t.ppf(0.975, dof)
    raw_se = math.sqrt(y_t.var(ddof=1) / len(y_t) + y_c.var(ddof=1) / len(y_c))
    return {"treatment": float(y_t.mean()), "control": float(y_c.mean()), "diff": float(diff), "ci": [float(diff - q * se), float(diff + q * se)],
            "p": float(p), "se": float(se), "se_without_cuped": float(raw_se),
            "variance_reduction": float(1 - (se / raw_se) ** 2) if raw_se > 0 else 0.0, "n_t": int(len(a)), "n_c": int(len(b))}


def sample_size(sd: float, lift: float, alpha: float = 0.05, power: float = 0.8) -> int:
    """Students per arm to detect `lift` in a mean with standard deviation `sd`."""
    if lift <= 0:
        return 0
    z = stats.norm.ppf(1 - alpha / 2) + stats.norm.ppf(power)
    return int(math.ceil(2 * (z * sd / lift) ** 2))
