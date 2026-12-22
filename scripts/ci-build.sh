#!/usr/bin/env bash
set -uo pipefail

log=$(mktemp) || exit
trap 'rm -f "$log"' EXIT
giode build "$@" 2>&1 | tee "$log"
status=$?
if (( status != 0 )) && [[ ${GITHUB_ACTIONS:-} == true ]]; then
    message=$(tail -n 25 "$log")
    message=${message//%/%25}
    message=${message//$'\r'/%0D}
    message=${message//$'\n'/%0A}
    printf '::error title=Giode packaging failed::%s\n' "$message"
fi
exit "$status"
