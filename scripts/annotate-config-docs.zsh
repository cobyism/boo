#!/usr/bin/env zsh
# annotate-config-docs.zsh — reproduces `ghostty +show-config --default
# --docs` output essentially verbatim, but inserts a small generated
# assessment block after each setting (after its last occurrence, for
# repeatable keys like `keybind`/`palette`) summarizing what's
# deterministically extractable from its own doc comment: value type,
# default, valid values/range, a `ghostty +list-*` command if the docs
# point at one instead of enumerating values, platform restrictions,
# minimum ghostty version, and runtime-behavior gotchas (restart
# required, only affects new windows, ...).
#
# Point is to let each setting's upstream doc text and boo's
# classification of it be read side by side, in place, rather than
# cross-referencing a separate table (see scripts/assess-config.zsh for
# that tabular form; both share scripts/lib/ghostty-assess.zsh).
#
# Usage:
#   zsh scripts/annotate-config-docs.zsh                                  # live
#   zsh scripts/annotate-config-docs.zsh docs/upstream/1.3.1/show-config-docs.txt > \
#     docs/upstream/1.3.1/show-config-docs.annotated.txt
#
# Prototype: not wired into boo, not consumed by anything else.

emulate -L zsh
setopt EXTENDED_GLOB PIPE_FAIL

here=${0:A:h}
source "$here/lib/ghostty-assess.zsh"

SRC=${1:-}

# Read the doc stream once into a temp file: parse_docs (pass 1) and the
# verbatim re-walk (pass 2) below both need the full stream, and re-
# invoking `ghostty +show-config` live a second time is both wasteful and
# not guaranteed byte-identical across runs.
tmp_docs=$(mktemp)
trap 'rm -f "$tmp_docs"' EXIT
read_docs "$SRC" > "$tmp_docs"

parse_docs "$tmp_docs"

rule() { print -r -- "# ${(l:74::─:)}"; }


# field LABEL TEXT — prints "# LABEL:    TEXT" with the label padded to a
# fixed column so the block reads as an aligned table.
field() {
  printf '# %-10s %s\n' "$1:" "$2"
}

format_annotation() {
  local key=$1
  rule
  print -r -- "# boo · $key"
  local kind_text=$RES_KIND
  [[ $RES_REPEATABLE == "true" ]] && kind_text+=" (repeatable)"
  field type "$kind_text"
  local def_text=$RES_DEFAULT
  [[ $RES_DEFAULT_AMBIG == "true" ]] && def_text+="  (see above)"
  field default "$def_text"
  if [[ -n $RES_VALID ]]; then
    local valid_text=$RES_VALID
    [[ $RES_VALIDAMBIG == "true" ]] && valid_text+="  (approximate — docs don't fully spell this out)"
    field valid "$valid_text"
  fi
  [[ -n $RES_GENERATE_CMD ]] && field generate "$RES_GENERATE_CMD"
  [[ -n $RES_PLATFORM ]] && field platform "${RES_PLATFORM//+/, }"
  [[ -n $RES_SINCE ]] && field since "$RES_SINCE"
  [[ -n $RES_EMPTYMEANS ]] && field "if empty" "$RES_EMPTYMEANS"
  if (( ${#RES_NOTES[@]} > 0 )); then
    local n
    for n in "${RES_NOTES[@]}"; do
      field note "$n"
    done
  fi
  rule
}

typeset -A seen_count
line=""

while IFS= read -r line; do
  print -r -- "$line"
  case $line in
    *' = '*)
      key=${line%% = *}
      value=${line#* = }
      [[ -z $key || $key == *[[:space:]]* ]] && continue
      (( seen_count[$key]++ ))
      if (( seen_count[$key] == occurrence_count[$key] )); then
        classify_key "$key"
        print -r -- ""
        format_annotation "$key"
        # extra newline after the annotation block, to separate it from the next setting
        print -r -- ""
      fi
      ;;
  esac
done < "$tmp_docs"
