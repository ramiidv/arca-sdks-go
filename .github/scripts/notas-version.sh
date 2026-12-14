#!/usr/bin/env bash
# Escribe en la salida la sección del CHANGELOG de una versión, sin su título.
# Falla si el tag no es vX.Y.Z o si la versión no tiene notas.
#
#   notas-version.sh v0.1.0 CHANGELOG.md
set -euo pipefail

tag=$1
changelog=$2

if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "El tag no es una versión (vX.Y.Z): $tag" >&2
  exit 1
fi
notas=$(awk -v titulo="## ${tag#v}" '
  /^## / { dentro = ($0 == titulo); next }
  dentro { print }
' "$changelog")
if [ -z "${notas//[[:space:]]/}" ]; then
  echo "El CHANGELOG no tiene notas para ${tag#v}" >&2
  exit 1
fi
printf '%s\n' "$notas"
