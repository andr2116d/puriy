#!/usr/bin/env bash
set -euo pipefail

# Uso: humo.sh <dirección de la web>
# Revisa que el entorno recién desplegado responde como debe, sin escribir nada en él: por eso corre
# igual en dev, qa y prod. Escribe una tabla en Markdown y sale con 1 si alguna revisión falla.
web=${1%/}
dominio=${web#https://}
fallas=0

# Justo después del apply, ECS puede seguir cambiando tareas y CloudFront terminando de propagar, por
# eso cada revisión se repite durante un minuto antes de darse por fallida.
revisar() {
  local nombre=$1 detalle intento
  shift
  for intento in 1 2 3 4 5 6; do
    if detalle=$("$@" 2>&1); then
      echo "| ✅ | $nombre | ${detalle//|/\\|} |"
      return
    fi
    [[ $intento -lt 6 ]] && sleep 10
  done
  echo "| ❌ | $nombre | ${detalle//|/\\|} |"
  fallas=$((fallas + 1))
}

recortar() {
  local texto=${1:-sin respuesta}
  echo "${texto:0:80}"
}

responde_200() {
  local codigo
  codigo=$(curl -s -o /dev/null -w '%{http_code}' "$1")
  echo "responde $codigo"
  [[ $codigo == 200 ]]
}

http_pasa_a_https() {
  local respuesta
  respuesta=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "http://$dominio/")
  echo "$respuesta"
  [[ $respuesta == "301 https://$dominio/" ]]
}

cabeceras_de_seguridad() {
  local cabeceras cabecera faltan=""
  cabeceras=$(curl -sI "$web/" | tr '[:upper:]' '[:lower:]')
  for cabecera in strict-transport-security content-security-policy x-content-type-options x-frame-options; do
    grep -q "^$cabecera:" <<< "$cabeceras" || faltan="$faltan $cabecera"
  done
  if [[ -n $faltan ]]; then
    echo "faltan:$faltan"
    return 1
  fi
  echo "HSTS, CSP, nosniff y frame DENY"
}

config_del_entorno() {
  local cuerpo
  cuerpo=$(curl -s "$web/config.json")
  if jq -e 'type == "object" and length > 0' <<< "$cuerpo" > /dev/null 2>&1; then
    echo "la escribió Terraform para este entorno"
    return
  fi
  recortar "$cuerpo"
  return 1
}

base_conectada() {
  local cuerpo
  cuerpo=$(curl -s "$web/api/salud/base")
  if jq -e '.base == "conectada" and .tls == true' <<< "$cuerpo" > /dev/null 2>&1; then
    jq -r '"conectada por TLS, \(.latenciaMs) ms"' <<< "$cuerpo"
    return
  fi
  recortar "$cuerpo"
  return 1
}

ciudades() {
  local cuerpo
  cuerpo=$(curl -s "$web/api/ciudades")
  if jq -e 'type == "array"' <<< "$cuerpo" > /dev/null 2>&1; then
    jq -r '"\(length) ciudades"' <<< "$cuerpo"
    return
  fi
  recortar "$cuerpo"
  return 1
}

echo "### Humo de $web"
echo
echo "| | Revisión | Resultado |"
echo "|---|---|---|"
revisar "La web carga" responde_200 "$web/"
revisar "HTTP pasa a HTTPS" http_pasa_a_https
revisar "Cabeceras de seguridad" cabeceras_de_seguridad
revisar "Configuración de la web" config_del_entorno
revisar "La API responde" responde_200 "$web/api/salud"
revisar "La API llega a PostgreSQL" base_conectada
revisar "La API lee la base" ciudades

((fallas == 0))
