#!/bin/sh
# changelog.sh — the changes since the last milestone, one file per change.
#
# Every pull request that changes what a user sees adds its own file under
# changelog.d/ instead of editing CHANGELOG.md, so two pull requests never
# write to the same lines. A milestone gathers them into CHANGELOG.md.
#
#   ./changelog.sh new <name> feature|fix   start a file for this change
#   ./changelog.sh show                     the notes the next milestone gets
#   ./changelog.sh check                    names and contents are well formed
#   ./changelog.sh release <x.y.z> "<title>"
#       writes them into CHANGELOG.md as v<x.y.z> and removes the files;
#       commit the result as the release, and tag it.
#
# A file is named <date>-<name>.<kind>.md, kind feature or fix, and holds one
# or more Markdown bullets ("- …"). Features come first in a milestone, fixes
# under "### Fixes"; each in the order of their file names, so by date.
set -eu
cd "$(dirname "$0")"
DIR=changelog.d

die() { echo "changelog: $*" >&2; exit 1; }

files() { # kind: the change files of that kind, oldest first
  ls "$DIR" 2>/dev/null | grep -E "\.$1\.md\$" | sort || true
}

# trim prints a file without its trailing blank lines.
trim() {
  awk '{ l[NR] = $0 } END { n = NR; while (n > 0 && l[n] ~ /^[[:space:]]*$/) n--; for (i = 1; i <= n; i++) print l[i] }' "$1"
}

check() {
  [ -d "$DIR" ] || die "there is no $DIR/"
  bad=$(ls "$DIR" | grep -vE '^(README\.md|[0-9]{4}-[0-9]{2}-[0-9]{2}-[a-z0-9.-]+\.(feature|fix)\.md)$' || true)
  [ -z "$bad" ] || die "not named <date>-<name>.<feature|fix>.md: $(echo $bad)"
  for f in $(files feature) $(files fix); do
    first=$(grep -v '^[[:space:]]*$' "$DIR/$f" | head -1)
    case "$first" in
      "-" | "- " | "-  "*) die "$DIR/$f starts with an empty bullet: left unwritten" ;;
      "- "*) ;;
      *) die "$DIR/$f has to start with a bullet ('- ')" ;;
    esac
  done
}

body() {
  feats=$(files feature)
  fixes=$(files fix)
  for f in $feats; do trim "$DIR/$f"; done
  if [ -n "$fixes" ]; then
    [ -n "$feats" ] && echo
    printf '### Fixes\n\n'
    for f in $fixes; do trim "$DIR/$f"; done
  fi
  return 0
}

case "${1:-}" in
  new)
    [ $# -eq 3 ] || die "usage: ./changelog.sh new <name> feature|fix"
    case "$3" in feature|fix) ;; *) die "the kind is feature or fix" ;; esac
    name=$(echo "$2" | tr 'A-Z_ ' 'a-z--' | tr -cd 'a-z0-9.-')
    [ -n "$name" ] || die "the name is empty"
    f="$DIR/$(date +%F)-$name.$3.md"
    [ -e "$f" ] && die "$f is there already"
    printf -- '- \n' > "$f"
    echo "$f"
    ;;
  show)
    check
    body
    ;;
  check)
    check
    ;;
  release)
    [ $# -eq 3 ] || die 'usage: ./changelog.sh release <x.y.z> "<title>"'
    echo "$2" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$' || die "a version is x.y.z, not $2"
    check
    [ -n "$(files feature)$(files fix)" ] || die "there is no change to release"
    grep -q "^## v$2 " CHANGELOG.md && die "v$2 is in CHANGELOG.md already"
    tmp=$(mktemp)
    { printf '## v%s — %s (%s)\n\n' "$2" "$3" "$(date +%F)"; body; echo; } > "$tmp.section"
    # The new milestone goes above the latest one, the first at the end.
    awk -v sec="$tmp.section" 'function put() { while ((getline l < sec) > 0) print l; done = 1 }
      /^## v/ && !done { put() } { print } END { if (!done) { print ""; put() } }' \
      CHANGELOG.md > "$tmp"
    mv "$tmp" CHANGELOG.md
    rm -f "$tmp.section"
    for f in $(files feature) $(files fix); do git rm -q "$DIR/$f"; done
    echo "v$2 is written: look at CHANGELOG.md and commit it"
    ;;
  *)
    sed -n '2,17p' "$0" | sed 's/^# \{0,1\}//'
    exit 2
    ;;
esac
