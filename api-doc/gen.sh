#!/bin/bash
set -euo pipefail

# https://github.com/aarioai/opt
. /opt/aa/lib/aa-posix-lib.sh

main(){
  Usage $# -ge 1 "$0 <project_root> [app_name...]${LF}Example: $0 ."
  local project_root="$1"
  shift
  project_root="$(AbsDir "project_root")"
  PanicIfNotDir "$project_root"
}
main "$@"