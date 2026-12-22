#!/usr/bin/env bash
set -uo pipefail

log=$(mktemp) || exit
trap 'rm -f "$log"' EXIT
# Enable the manual installer controls for direct desktop releases.
# The workflow embeds the automatic check tag separately for all targets.
if [[ ${GIODE_VERSION:-} =~ ^v?[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
    case " $* " in
        *" windows-installer "*|*" dmg "*|*" deb "*|*" rpm "*)
            marker=internal/updates/release_tag_generated.go
            (set -C; printf 'package updates\n\nfunc init() { releaseTag = "%s" }\n' "$GIODE_VERSION" > "$marker") || exit
            trap 'rm -f "$log" "$marker"' EXIT
            ;;
    esac
fi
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
