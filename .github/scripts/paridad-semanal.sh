#!/usr/bin/env bash
# Compara este módulo con un checkout de arca-sdks (con la historia completa) y
# escribe un informe en Markdown.
# Uso: paridad-semanal.sh DIR_GO DIR_TS INFORME
set -euo pipefail

dir_go=$(cd "$1" && pwd)
dir_ts=$(cd "$2" && pwd)
informe=$3

ref=$(cat "$dir_go/testdata/REF")
commit=$(git -C "$dir_ts" rev-parse HEAD)

estado=0
controles=$(cd "$dir_go" && go run ./internal/paridad -ts "$dir_ts") || estado=$?
# go run termina con 1 tanto si el programa encontró diferencias como si no pudo
# correr: sin nada en la salida, es un error.
if [ "$estado" -ne 0 ] && [ -z "$controles" ]; then
  echo "No se pudo comparar." >&2
  exit 1
fi
api=$(git -C "$dir_ts" diff --stat=120 "$ref" "$commit" -- 'packages/*/api/*.api.md')

diferencias=false
if [ "$estado" -ne 0 ] || [ -n "$api" ]; then diferencias=true; fi

{
  echo "Comparación con arca-sdks en \`$commit\` (\`testdata/REF\` es \`$ref\`)."
  echo
  echo "### WSDL y operaciones"
  echo
  echo "$controles"
  echo
  echo "### Cambios en la API pública de TS desde REF"
  echo
  if [ -n "$api" ]; then
    printf '```\n%s\n```\n\n' "$api"
    echo "https://github.com/ramiidv/arca-sdks/compare/$ref...$commit"
  else
    echo "Ninguno."
  fi
} > "$informe"

cat "$informe"
if [ -n "${GITHUB_OUTPUT:-}" ]; then
  { echo "diferencias=$diferencias"; echo "commit=$commit"; } >> "$GITHUB_OUTPUT"
fi
