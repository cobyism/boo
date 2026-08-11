# ghostty-assess.zsh — shared parsing/classification core, sourced by
# scripts/assess-config.zsh and scripts/annotate-config-docs.zsh. Not
# meant to be run directly.
#
# Parses `ghostty +show-config --default --docs` (or a snapshot file) and
# classifies each setting: value kind, valid values/range when the docs
# state one unambiguously, whether the docs point at a `ghostty +list-*`
# command instead of enumerating values, platform restrictions, the
# ghostty version it was introduced in, runtime-behavior gotchas (restart
# required, only affects new windows, ...), and — for empty defaults —
# what the docs say that emptiness means.
#
# Prototype: not wired into boo, not consumed by the Go tool
# (scripts/assess-config/main.go). Point is to validate the detection
# heuristics with cheap, fast iteration before committing to Go.

zmodload zsh/pcre
setopt REMATCH_PCRE

read_docs() {
  local src=$1
  if [[ -n $src ]]; then
    cat -- "$src"
  else
    command ghostty +show-config --default --docs
  fi
}

ghostty_version() {
  local src=$1
  if [[ -n $src ]]; then
    # src is a snapshot file like docs/upstream/<version>/show-config-docs.txt
    print -r -- "${${src:h}:t}"
  else
    command ghostty --version | head -1 | awk '{print $2}'
  fi
}

trim() {
  local s=$1
  s=${s##[[:space:]]#}
  s=${s%%[[:space:]]#}
  print -rn -- "$s"
}

# --- pass 1: parse show-config --docs into per-key doc/default records ----
#
# Populates the globals: order (array, first-seen key order), doc_of,
# default_of, occurrence_count, defaults_concat (all keyed by setting
# name). defaults_concat values are \x1f-joined for repeated keys.

typeset -ga order
typeset -gA doc_of default_of occurrence_count defaults_concat

# Sets $FLUSHED and clears doc_buf. Deliberately not called via `$(...)` —
# a command-substitution subshell would clear doc_buf in the subshell
# only, leaving the real one to grow across every subsequent key.
_flush_doc() {
  local joined="${(pj:\n:)doc_buf}"
  doc_buf=()
  FLUSHED=$(trim "$joined")
}

parse_docs() {
  local src=$1
  local -a doc_buf
  local last_doc="" FLUSHED="" line key value d

  order=()
  doc_of=() default_of=() occurrence_count=() defaults_concat=()

  while IFS= read -r line; do
    case $line in
      '# '*)
        doc_buf+=("${line#\# }")
        ;;
      '#')
        doc_buf+=("")
        ;;
      '')
        # blank separator between doc lines; leave any accumulated doc alone
        ;;
      *' = '*)
        key=${line%% = *}
        value=${line#* = }
        [[ -z $key || $key == *[[:space:]]* ]] && continue
        if (( ${+occurrence_count[$key]} )); then
          (( occurrence_count[$key]++ ))
          defaults_concat[$key]+=$'\x1f'"$value"
          doc_buf=() # repeated key: discard interstitial doc noise
        else
          _flush_doc
          d=$FLUSHED
          if [[ -z $d ]]; then
            d=$last_doc
          else
            last_doc=$d
          fi
          doc_of[$key]=$d
          default_of[$key]=$value
          defaults_concat[$key]=$value
          occurrence_count[$key]=1
          order+=("$key")
        fi
        ;;
    esac
  done < <(read_docs "$src")
}

# --- pass 2: classify each key --------------------------------------------

# Value-shape regexes, checked against the raw default string.
re_bool='^(true|false)$'
re_int='^-?[0-9]+$'
re_float='^-?[0-9]*\.[0-9]+$'
re_hexcolor='^#[0-9a-fA-F]{6}$'
re_kv='^[^=:]+[=:]' # "N=#hex", "wght=400", "title:\"...\",action:\"...\""

re_since='(?i)Available since:?\s+([0-9]+\.[0-9]+(?:\.[0-9]+)?)'
# Ghostty has no Windows build; the plain-English plural "windows" (GUI
# windows, e.g. "applies to new windows") vastly outnumbers any OS
# reference, so "Windows" is deliberately not a platform token.
platform_tokens=(macOS Linux "GTK Wayland" GTK)

re_int_range='(?i)integers?\s+between\s*`?(-?[0-9]+)`?\s+and\s*`?(-?[0-9]+)`?'
re_clamp_float='(?i)less than (-?[0-9]+(?:\.[0-9]+)?) or greater than (-?[0-9]+(?:\.[0-9]+)?) will be clamped'
# Generic "a value between X and Y": a range is stated but, unlike
# re_int_range, it doesn't say "integers", so whether fractional values
# are allowed can't be inferred from the bound digits alone (e.g.
# minimum-contrast: bounds are 1 and 21, but "1.1 is a good value").
# Reported as an ambiguous range rather than guessed.
re_value_range='(?i)\bvalues?\s+(?:is |are |can be )?between (-?[0-9]+(?:\.[0-9]+)?) and (-?[0-9]+(?:\.[0-9]+)?)'
re_valid_hdr='(?i)^(valid|available) values'
re_bullet='^\*\s+`([^`]+)`'
# A literal `ghostty +list-X` command name: unambiguous, no prose-shape
# heuristics involved, and a stronger signal than the bulleted-list mining
# below — it means the valid set isn't fixed at all, but must be queried
# from the running binary (font-family -> `ghostty +list-fonts`, etc).
re_generate_cmd='\bghostty \+list-[a-zA-Z-]+'

# Runtime-behavior gotchas: literal phrase -> canonical short note. Order
# matters where phrases overlap (e.g. "cannot be reloaded" is checked
# before the unrelated "can be reloaded" so the negation isn't masked).
typeset -ga note_patterns note_texts
note_patterns=(
  '(?i)cannot be reloaded at runtime'
  '(?i)(?:must (?:fully )?restart|requires restarting) ghostty'
  '(?i)\bcan be reloaded at runtime\b'
  '(?i)only (?:affects?|applies? to) new (?:terminal|window|tab|surface)'
  '(?i)requires? [a-z ]*permissions?\b'
  '(?i)\bonly takes effect if\b'
)
note_texts=(
  "cannot be reloaded at runtime — requires restarting Ghostty"
  "requires restarting Ghostty to take effect"
  "can be reloaded at runtime"
  "runtime changes only affect new terminals/windows, not existing ones"
  "requires an OS permission grant"
  "conditional — only takes effect under specific conditions, see docs"
)

# Sets RES_VALID, RES_KINDHINT, RES_VALIDAMBIG from $cur_flat / $cur_lines
# (the current key's flattened doc and its doc split into lines, set by
# the caller below).
classify_valid() {
  RES_VALID="" RES_KINDHINT="" RES_VALIDAMBIG="false"

  if [[ $cur_flat =~ $re_int_range ]]; then
    RES_VALID="${match[1]}..${match[2]}"
    RES_KINDHINT="int"
    return
  fi
  if [[ $cur_flat =~ $re_clamp_float ]]; then
    RES_VALID="${match[1]}..${match[2]}"
    RES_KINDHINT="float"
    return
  fi
  if [[ $cur_flat =~ $re_value_range ]]; then
    RES_VALID="${match[1]}..${match[2]}"
    RES_VALIDAMBIG="true"
    return
  fi

  # cur_lines is 1-indexed (zsh default); start=0 means "no header found".
  local -i start=0 i=1
  local l t
  for l in "${cur_lines[@]}"; do
    t=$(trim "$l")
    if [[ $t =~ $re_valid_hdr ]]; then
      start=$i
      break
    fi
    (( i++ ))
  done
  (( start == 0 )) && return

  local -a vals
  local saw_non_bullet="false"
  local -i n=${#cur_lines[@]}
  for (( i = start + 1; i <= n; i++ )); do
    t=$(trim "${cur_lines[$i]}")
    [[ -z $t ]] && continue
    if [[ $t =~ $re_bullet ]]; then
      vals+=("${match[1]}")
    elif [[ $t == '*'* ]]; then
      # bullet without a backtick token (e.g. "a nonnegative integer
      # specifying ..." prose) — can't express as an enum value.
      saw_non_bullet="true"
    fi
    # else: continuation/description line for the previous bullet; ignore.
  done
  (( ${#vals[@]} == 0 )) && return
  RES_VALID="${(j:|:)vals}"
  RES_KINDHINT="enum"
  RES_VALIDAMBIG=$saw_non_bullet
}

# Sets RES_PLATFORM from $cur_prose (bullet-stripped doc text, set by the
# caller). Checks both "only ... TOKEN" and "TOKEN ... only" orderings —
# ghostty's docs use both ("GTK only." vs "only supported on macOS").
classify_platform() {
  local -a found
  local tok fwd bwd
  for tok in "${platform_tokens[@]}"; do
    fwd="(?i:only)\\b(?:(?!\\.|,| since | because | as ).){0,80}?\\b${tok}\\b"
    bwd="\\b${tok}\\b(?:(?!\\.).){0,20}?(?i:only)\\b"
    if [[ $cur_prose =~ $fwd || $cur_prose =~ $bwd ]]; then
      found+=("$tok")
    fi
  done
  found=("${(@o)found}")
  RES_PLATFORM="${(j:+:)found}"
}

# Sets RES_EMPTYMEANS from $cur_flat.
classify_empty_meaning() {
  RES_EMPTYMEANS=""
  local -a sentences
  sentences=("${(@s:. :)cur_flat}")
  local s
  for s in "${sentences[@]}"; do
    if [[ ${(L)s} == *empty* ]]; then
      RES_EMPTYMEANS=$(trim "$s")
      return
    fi
  done
}

# Sets RES_NOTES (array) from $cur_flat: canonical short gotcha notes for
# whichever literal phrases in note_patterns/note_texts matched.
classify_notes() {
  RES_NOTES=()
  local -i i
  for (( i = 1; i <= ${#note_patterns[@]}; i++ )); do
    [[ $cur_flat =~ ${note_patterns[$i]} ]] && RES_NOTES+=("${note_texts[$i]}")
  done
}

# classify_key KEY — sets RES_KIND, RES_REPEATABLE, RES_DEFAULT,
# RES_DEFAULT_AMBIG, RES_VALID, RES_VALIDAMBIG, RES_GENERATE_CMD,
# RES_PLATFORM, RES_SINCE, RES_EMPTYMEANS, RES_NOTES (array) for the given
# key. Requires parse_docs to have already populated doc_of/default_of/etc.
classify_key() {
  local key=$1
  local doc=${doc_of[$key]} def=${default_of[$key]}
  local -i occ=${occurrence_count[$key]}
  local -a cur_lines kept words all_defaults distinct_defaults
  local l t

  RES_REPEATABLE="false"
  (( occ > 1 )) && RES_REPEATABLE="true"

  RES_DEFAULT_AMBIG="false"
  RES_DEFAULT=$def
  if [[ $RES_REPEATABLE == "true" ]]; then
    all_defaults=("${(@ps:\x1f:)defaults_concat[$key]}")
    distinct_defaults=("${(u)all_defaults[@]}")
    if (( ${#distinct_defaults[@]} > 1 )); then
      RES_DEFAULT_AMBIG="true"
      RES_DEFAULT="(${occ} built-in defaults)"
    fi
  fi
  [[ -z $RES_DEFAULT ]] && RES_DEFAULT="(empty)"

  cur_lines=("${(@f)doc}")
  words=(${=doc})
  cur_flat="${(j: :)words}"

  # Bullet-stripped prose, for platform-restriction sentence mining: a
  # per-value note like "* `non-native` - (macOS only) ..." shouldn't make
  # the whole setting look macOS-only.
  kept=()
  for l in "${cur_lines[@]}"; do
    t=$(trim "$l")
    [[ $t == '*'* ]] && continue
    kept+=("$l")
  done
  cur_prose="${(j: :)kept}"

  RES_SINCE=""
  [[ $cur_flat =~ $re_since ]] && RES_SINCE="${match[1]}"

  RES_GENERATE_CMD=""
  [[ $cur_flat =~ $re_generate_cmd ]] && RES_GENERATE_CMD=$MATCH

  classify_valid
  local kindhint=$RES_KINDHINT
  RES_VALIDAMBIG=$RES_VALIDAMBIG
  if [[ -n $RES_GENERATE_CMD && -z $kindhint ]]; then
    kindhint="enum-dynamic"
  fi

  classify_platform # sets RES_PLATFORM

  RES_EMPTYMEANS=""
  if [[ -z $def && $RES_REPEATABLE == "false" ]]; then
    classify_empty_meaning
  fi

  classify_notes # sets RES_NOTES

  # kind: repeatable/compound > doc-stated range/enum/generate-cmd > bare
  # shape of the default value > "no signal at all".
  if [[ $RES_REPEATABLE == "true" && $def =~ $re_kv ]]; then
    RES_KIND="compound"
  elif [[ $RES_REPEATABLE == "true" ]]; then
    RES_KIND="repeated-string"
  elif [[ -n $kindhint ]]; then
    RES_KIND=$kindhint
  elif [[ $def =~ $re_bool ]]; then
    RES_KIND="bool"
  elif [[ $def =~ $re_hexcolor ]]; then
    RES_KIND="color"
  elif [[ $def =~ $re_int ]]; then
    RES_KIND="int"
  elif [[ $def =~ $re_float ]]; then
    RES_KIND="float"
  elif [[ -z $def ]]; then
    RES_KIND="string?" # shape gives no signal; see valid/emptyMeans/doc
  else
    RES_KIND="string"
  fi
}
