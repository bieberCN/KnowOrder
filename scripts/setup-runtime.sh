#!/usr/bin/env bash
set -euo pipefail

root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
mode="${1:---start}"
case "$mode" in --start|--prepare-only|--check) ;; *) echo 'Usage: bash scripts/setup-runtime.sh [--start|--prepare-only|--check]' >&2; exit 2;; esac
python3 "$root/scripts/prepare-runtime.py"
if [[ "$mode" == --prepare-only ]]; then exit 0; fi
if [[ "$mode" == --check ]]; then
  for tool in git docker python3 curl; do command -v "$tool" || true; done
  printf 'Source present: '; [[ -f "$root/weknora/docker-compose.yml" ]] && echo yes || echo no
  echo 'No installation, download or service startup attempted.'
  exit 0
fi

if [[ ! -f "$root/weknora/docker-compose.yml" ]]; then
  bash "$root/scripts/import-weknora.sh"
fi
python3 "$root/scripts/prepare-runtime.py"

if ! command -v docker >/dev/null; then
  # Amazon Linux 2023's supported distribution package.
  . /etc/os-release
  [[ "$ID" == amzn && "$VERSION_ID" == 2023 ]] || { echo 'Automatic Docker installation currently supports Amazon Linux 2023. Install Docker for your OS and rerun.' >&2; exit 1; }
  sudo dnf install -y docker
fi
if ! docker info >/dev/null 2>&1; then
  sudo systemctl enable --now docker
fi

docker_cmd=(docker --config "$root/.runtime/docker")
if ! "${docker_cmd[@]}" info >/dev/null 2>&1; then
  docker_cmd=(sudo docker --config "$root/.runtime/docker")
  "${docker_cmd[@]}" info >/dev/null
fi

compose_ok=false
if compose_found="$("${docker_cmd[@]}" compose version --short 2>/dev/null)"; then
  if python3 - "$compose_found" <<'PY'
import re,sys
m=re.search(r'(\d+)\.(\d+)\.(\d+)',sys.argv[1])
raise SystemExit(0 if m and tuple(map(int,m.groups())) >= (2,24,4) else 1)
PY
  then compose_ok=true; fi
fi
if [[ "$compose_ok" != true ]]; then
  compose_version=v5.8.1
  case "$(uname -m)" in
    x86_64) compose_arch=x86_64; compose_sha=cf2713394ca63900da5d00e0be12045634cea93a504e1ab2f2ae24eed7f2d359;;
    aarch64|arm64) compose_arch=aarch64; compose_sha=e169103deb35aa6633a78eca0a2a0658275d573dd689a33c839c71badfa00cce;;
    *) echo 'Unsupported Compose architecture.' >&2; exit 1;;
  esac
  plugin_dir="$root/.runtime/docker/cli-plugins"
  mkdir -p "$plugin_dir"
  binary="$(mktemp "$root/.runtime/compose-download.XXXXXXXX")"
  trap 'rm -f -- "$binary"' EXIT
  curl --fail --location --retry 2 --connect-timeout 15 --max-time 300 "https://github.com/docker/compose/releases/download/$compose_version/docker-compose-linux-$compose_arch" -o "$binary"
  printf '%s  %s\n' "$compose_sha" "$binary" | sha256sum --check --status
  chmod 0755 "$binary"
  mv -- "$binary" "$plugin_dir/docker-compose"
  trap - EXIT
fi

"${docker_cmd[@]}" compose version
compose=("${docker_cmd[@]}" compose --project-name knoworder --project-directory "$root/weknora" --env-file "$root/.runtime/.env" -f "$root/weknora/docker-compose.yml" -f "$root/deploy/compose.local.yml")
"${compose[@]}" config --quiet
"${compose[@]}" pull postgres redis docreader app frontend
"${compose[@]}" up --no-build -d --wait --wait-timeout 300 postgres redis docreader app frontend
"${compose[@]}" ps
python3 - "$root/.runtime/.env" <<'PY'
import sys,urllib.request
values=dict(line.strip().split('=',1) for line in open(sys.argv[1]) if line.strip() and not line.startswith('#'))
url='http://127.0.0.1:'+values['FRONTEND_PORT']
with urllib.request.urlopen(url,timeout=15) as r:
    if r.status != 200:
        raise SystemExit('Frontend HTTP check failed.')
print('Frontend HTTP ready:',url)
print('Next: register an account and configure chat + embedding models in the Web UI.')
PY
