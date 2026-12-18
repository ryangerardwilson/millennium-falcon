#!/usr/bin/env bash
set -euo pipefail

action="${1:-list}"
target="${2:-}"
books_dir="$HOME/Books"

json_message() {
  jq -cn --arg message "$1" '{ok: false, message: $message, books: []}'
}

list_books() {
  if [[ ! -d "$books_dir" ]]; then
    json_message "BOOKS DIRECTORY NOT FOUND"
    return 0
  fi

  find "$books_dir" -maxdepth 1 -type f \
    \( -iname '*.pdf' -o -iname '*.epub' -o -iname '*.mobi' -o -iname '*.djvu' \) \
    -print0 \
    | sort -z \
    | jq -Rsc '
      def book_name:
        split("/")[-1]
        | sub("\\.[^.]*$"; "")
        | gsub("[_-]+"; " ")
        | gsub("\\s+"; " ")
        | gsub("^\\s+|\\s+$"; "")
        | split(" ")
        | map(if test("^[A-Z0-9]+$") then . else (.[0:1] | ascii_upcase) + .[1:] end)
        | join(" ");

      split("\u0000")[:-1]
      | map({
          name: (. | book_name),
          path: .,
          tags: (. | book_name | ascii_downcase)
        })
      | {ok: true, message: "", books: .}
    '
}

open_book() {
  local resolved_dir resolved_target
  local -a opener

  resolved_dir="$(realpath -m -- "$books_dir")"
  resolved_target="$(realpath -m -- "$target")"

  if [[ "$resolved_target" != "$resolved_dir/"* || ! -f "$resolved_target" ]]; then
    notify-send "Book not found" "$target" >/dev/null 2>&1 || true
    exit 2
  fi

  case "${resolved_target##*.}" in
    pdf|PDF)
      opener=(zathura "$resolved_target")
      ;;
    *)
      opener=(xdg-open "$resolved_target")
      ;;
  esac

  setsid -f uwsm-app -- "${opener[@]}" >/dev/null 2>&1
}

case "$action" in
  list)
    list_books
    ;;
  open)
    open_book
    ;;
  *)
    printf 'Usage: %s list|open PATH\n' "$(basename "$0")" >&2
    exit 2
    ;;
esac
