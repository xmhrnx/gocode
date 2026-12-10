#!/usr/bin/env python3
"""Generate GoCode's text token price snapshot from a models.dev checkout."""

import json
import re
import subprocess
import sys
import tomllib
from pathlib import Path


def rates(inp, out):
    if "price" not in inp or "price" not in out:
        return None
    result = {"input": inp["price"], "output": out["price"]}
    for kind in ("read", "write"):
        if kind in inp.get("cache", {}):
            result[f"cache_{kind}"] = inp["cache"][kind]
    return result


def text_rates(cost):
    text = cost.get("text", {})
    inp, out = text.get("input", {}), text.get("output", {})
    base = rates(inp, out)
    if base is None:
        if {"input", "output"} <= cost.keys():
            return {k: cost[k] for k in ("input", "output", "cache_read", "cache_write") if k in cost}
        return None
    # Include plain context tiers. Ignore time, account and service-tier
    # multipliers. Those need an authoritative provider-reported charge.
    overrides = []
    for direction, item in enumerate((inp, out)):
        for override in item.get("overrides", []):
            when = override.get("when", {})
            if when.keys() == {"context"} and isinstance(when["context"], dict) and when["context"].keys() == {"gt"}:
                overrides.append((when["context"]["gt"], direction, override))
    tiers = []
    current = [inp.copy(), out.copy()]
    for threshold in sorted({item[0] for item in overrides}):
        for at, direction, override in overrides:
            if at == threshold:
                current[direction].update(override)
        tiers.append({"over": threshold, "rates": rates(*current)})
    if tiers:
        base["tiers"] = tiers
    return base


def main(src):
    here = Path(__file__).resolve().parents[1] / "internal" / "providers"
    builtins = set()
    for file in ("catalog.go", "catalog_hosted.go"):
        builtins.update(re.findall(r'\{ID: "([^"]+)"', (here / file).read_text()))
    aliases = {"gemini": "google", "fireworks": "fireworks-ai", "dashscope": "alibaba"}
    # These GoCode IDs are generic deployment URLs, local servers or plans.
    omit = {"bedrock", "azure-openai", "huggingface", "lmstudio", "ollama", "llamacpp", "vllm", "jan", "localai", "koboldcpp", "textgen-webui", "ollama-cloud"}
    prices = {}
    for provider in sorted(builtins - omit):
        directory = src / "providers" / aliases.get(provider, provider) / "models"
        models = {}
        for path in sorted(directory.rglob("*.toml")):
            model = tomllib.loads(path.read_text())
            rate = text_rates(model.get("cost", {}))
            if rate is not None:
                models[path.relative_to(directory).with_suffix("").as_posix()] = rate
        if models:
            prices[provider] = models
    revision = subprocess.check_output(["git", "-C", src, "rev-parse", "HEAD"], text=True).strip()
    snapshot = {"source": f"https://github.com/anomalyco/models.dev/tree/{revision}", "providers": prices}
    (here / "model_prices.json").write_text(json.dumps(snapshot, separators=(",", ":"), sort_keys=True) + "\n")


if __name__ == "__main__":
    main(Path(sys.argv[1]).resolve())
