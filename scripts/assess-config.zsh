#!/usr/bin/env zsh
# assess-config.zsh — Zsh prototype of the ghostty config classification
# logic (see scripts/assess-config/main.go, the Go version this mirrors).
# Classification itself lives in scripts/lib/ghostty-assess.zsh, shared
# with scripts/annotate-config-docs.zsh.
#
# Usage:
#   zsh scripts/assess-config.zsh                                   # live
#   zsh scripts/assess-config.zsh docs/upstream/1.3.1/show-config-docs.txt
#
# Purely a prototype: not wired into boo, not consumed by the Go tool.
# Point is to validate the detection heuristics with cheap, fast
# iteration before committing to a Go implementation.
#
# Output: TOON (https://toonformat.dev), same shape as the Go tool's
# output, to make comparison easy, e.g.:
#   diff <(go run ./scripts/assess-config) <(zsh scripts/assess-config.zsh)

emulate -L zsh
setopt EXTENDED_GLOB PIPE_FAIL

here=${0:A:h}
source "$here/lib/ghostty-assess.zsh"

SRC=${1:-}

toon_quote() {
  local s=$1 needs=0
  [[ -z $s ]] && needs=1
  [[ $s != "${s## }" || $s != "${s%% }" ]] && needs=1
  [[ $s == (true|false|null) ]] && needs=1
  [[ $s == (-|\#)* ]] && needs=1
  [[ $s == (-|)[0-9]##(|.[0-9]##) ]] && needs=1
  [[ $s == *[,:\"\\\[\]\{\}]* ]] && needs=1
  [[ $s == *[$'\n\r\t']* ]] && needs=1
  if (( ! needs )); then
    print -rn -- "$s"
    return
  fi
  local esc=${s//\\/\\\\}
  esc=${esc//\"/\\\"}
  esc=${esc//$'\n'/\\n}
  esc=${esc//$'\r'/\\r}
  esc=${esc//$'\t'/\\t}
  print -rn -- "\"$esc\""
}

toon_row() {
  local -a fields=("$@")
  local out="  " f first=1
  for f in "${fields[@]}"; do
    (( first )) || out+=","
    first=0
    out+="$(toon_quote "$f")"
  done
  print -r -- "$out"
}

parse_docs "$SRC"

typeset -A row_of # key -> finished TOON row text

for key in "${order[@]}"; do
  classify_key "$key"
  notes="${(j:; :)RES_NOTES}"
  row_of[$key]=$(toon_row "$key" "$RES_KIND" "$RES_REPEATABLE" "$RES_DEFAULT" "$RES_DEFAULT_AMBIG" \
    "$RES_VALID" "$RES_VALIDAMBIG" "$RES_GENERATE_CMD" "$RES_PLATFORM" "$RES_SINCE" "$RES_EMPTYMEANS" "$notes")
done

version=$(ghostty_version "$SRC")
print -r -- "ghosttyVersion: $version"
print -r -- "settings[${#order[@]}]{key,kind,repeatable,default,defaultAmbiguous,valid,validAmbiguous,generateCmd,platform,since,emptyMeans,notes}:"
for key in "${(ok)row_of[@]}"; do
  print -r -- "${row_of[$key]}"
done
