#!/usr/bin/env python3
"""Generate GoCode's text token price snapshot from a models.dev checkout."""

import json
import re
import subprocess
import sys
import tomllib
from pathlib import Path
from urllib.parse import urlsplit


def cache_rates(item):
    cache = item.get("cache", {})
    result = {}
    if "read" in cache:
        result["cache_read"] = cache["read"]
    for write in (cache.get("write"), cache.get("explicit", {}).get("write")):
        # Like OpenCode, use the first listed TTL when the usage count has
        # no TTL breakdown.
        if isinstance(write, dict):
            write = next(iter(write.values()), None)
        if write is not None:
            result["cache_write"] = write
            break
    return result


def text_rates(cost):
    text = cost.get("text", {})
    inp, out = text.get("input", {}), text.get("output", {})
    if "price" not in inp or "price" not in out:
        if {"input", "output"} <= cost.keys():
            return {k: cost[k] for k in ("input", "output", "cache_read", "cache_write") if k in cost}
        return None
    if any(item.get("unit", "token") != "token" for item in (inp, out)):
        return None
    base = {"input": inp["price"], "output": out["price"], **cache_rates(inp)}
    # Include plain context tiers. Ignore time, account and service-tier
    # multipliers. Those need an authoritative provider-reported charge.
    overrides = []
    for direction, item in (("input", inp), ("output", out)):
        for override in item.get("overrides", []):
            when = override.get("when", {})
            context = when.get("context")
            if when.keys() != {"context"} or not isinstance(context, dict):
                continue
            if context.keys() == {"gt"}:
                threshold = context["gt"]
            elif context.keys() == {"gte"}:
                threshold = context["gte"] - 1
            else:
                continue
            changes = cache_rates(override) if direction == "input" else {}
            if "price" in override:
                changes[direction] = override["price"]
            overrides.append((threshold, changes))
    tiers = []
    current = base.copy()
    for threshold in sorted({item[0] for item in overrides}):
        for at, changes in overrides:
            if at == threshold:
                current.update(changes)
        tiers.append({"over": threshold, "rates": current.copy()})
    if tiers:
        base["tiers"] = tiers
    return base


def main(src):
    here = Path(__file__).resolve().parents[1] / "internal" / "providers"
    directory = json.loads((here / "directory.json").read_text())["providers"]
    known = {provider["id"] for provider in directory if provider["category"] in ("cloud", "router")}
    for file in ("catalog.go", "catalog_hosted.go"):
        known.update(re.findall(r'\{ID: "([^"]+)"', (here / file).read_text()))
    aliases = {"gemini": "google", "fireworks": "fireworks-ai", "dashscope": "alibaba", "together": "togetherai"}
    # These GoCode IDs are generic deployment URLs, local servers or plans.
    omit = {"bedrock", "azure-openai", "huggingface", "lmstudio", "ollama", "llamacpp", "vllm", "jan", "localai", "koboldcpp", "textgen-webui", "ollama-cloud"}
    known -= omit
    canonical_ids = {id: id for id in known - aliases.keys()}
    canonical_ids.update({upstream: id for id, upstream in aliases.items() if id in known})
    protocols = {"@ai-sdk/openai-compatible": "openai", "@ai-sdk/anthropic": "anthropic"}
    prices, endpoints = {}, {}
    for path in sorted((src / "providers").glob("*/provider.toml")):
        upstream = path.parent.name
        if upstream in omit:
            continue
        provider = canonical_ids.get(upstream, upstream)
        definition = tomllib.loads(path.read_text())
        style = protocols.get(definition.get("npm"))
        endpoint = definition.get("api", "").rstrip("/")
        url = urlsplit(endpoint)
        match_endpoint = (
            style and url.scheme == "https" and url.hostname
            and url.username is None and not (url.query or url.fragment)
        )
        if match_endpoint:
            endpoints.setdefault(style, {}).setdefault(endpoint, set()).add(provider)
        if upstream not in canonical_ids and not match_endpoint:
            continue
        model_dir = path.parent / "models"
        models = {}
        for model_path in sorted(model_dir.rglob("*.toml")):
            model = tomllib.loads(model_path.read_text())
            rate = text_rates(model.get("cost", {}))
            if rate is not None:
                models[model_path.relative_to(model_dir).with_suffix("").as_posix()] = rate
        if models:
            prices[provider] = models
    # Several providers or plans can share an endpoint. Keep those endpoints
    # marked as ambiguous, so a custom entry never silently selects a plan.
    endpoint_ids = {
        style: {url: next(iter(ids)) if len(ids) == 1 else "" for url, ids in by_url.items()}
        for style, by_url in endpoints.items()
    }
    revision = subprocess.check_output(["git", "-C", src, "rev-parse", "HEAD"], text=True).strip()
    snapshot = {
        "source": f"https://github.com/anomalyco/models.dev/tree/{revision}",
        "providers": prices,
        "endpoints": endpoint_ids,
    }
    (here / "model_prices.json").write_text(json.dumps(snapshot, separators=(",", ":"), sort_keys=True) + "\n")


if __name__ == "__main__":
    main(Path(sys.argv[1]).resolve())
