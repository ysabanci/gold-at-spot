# changelog.d

What changed since the last milestone, one file per change: a pull request
adds its own file here instead of editing CHANGELOG.md, so two pull requests
never write to the same lines.

    ./changelog.sh new early-close feature    # → changelog.d/<date>-early-close.feature.md
    ./changelog.sh show                       # the next milestone's notes
    ./changelog.sh release 1.1.0 "Title"      # into CHANGELOG.md, files removed

A file is `<date>-<name>.<feature|fix>.md` and holds one or more Markdown
bullets, written as CHANGELOG.md's are: what changed for the person using it,
and why. A change nobody sees (a refactor, a test) needs no file.
