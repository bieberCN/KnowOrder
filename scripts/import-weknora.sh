#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
target="$repo_root/weknora"
source_url="https://github.com/Tencent/WeKnora.git"
source_sha="71c32af9273482e0dad013d0e3bea2f4d719516c"

command -v git >/dev/null || { echo 'Git is required.' >&2; exit 1; }
command -v python3 >/dev/null || { echo 'Python 3 is required.' >&2; exit 1; }

if [[ -e "$target" || -L "$target" ]]; then
  python3 - "$target" "$source_sha" <<'PY'
import json, sys
from pathlib import Path
root=Path(sys.argv[1])
marker=root/'.knoworder-upstream.json'
if root.is_symlink() or not marker.is_file():
    raise SystemExit('Refusing to overwrite existing unmarked weknora directory.')
data=json.loads(marker.read_text())
if data.get('commit') != sys.argv[2] or not (root/'go.mod').is_file() or not (root/'LICENSE').is_file():
    raise SystemExit('Existing source does not match the requested baseline; review before replacing.')
print('WeKnora source already present; no files changed.')
PY
  exit 0
fi

fetch_dir="$(mktemp -d "${TMPDIR:-/tmp}/knoworder-fetch.XXXXXXXX")"
stage_dir="$(mktemp -d "$repo_root/.weknora-import.XXXXXXXX")"
cleanup() { rm -rf -- "$fetch_dir" "$stage_dir"; }
trap cleanup EXIT

git init --quiet "$fetch_dir"
GIT_TERMINAL_PROMPT=0 git -C "$fetch_dir" fetch --no-tags --depth=1 "$source_url" "$source_sha"
actual_sha="$(git -C "$fetch_dir" rev-parse FETCH_HEAD)"
[[ "$actual_sha" == "$source_sha" ]] || { echo 'Source commit verification failed.' >&2; exit 1; }
git -C "$fetch_dir" archive --format=tar "$actual_sha" | tar -xf - -C "$stage_dir"

python3 - "$stage_dir" "$source_sha" "$source_url" <<'PY'
import json, sys
from pathlib import Path
root=Path(sys.argv[1])
if not (root/'LICENSE').is_file() or not (root/'frontend/package.json').is_file():
    raise SystemExit('Expected source and license files are missing.')
if not (root/'go.mod').read_text().startswith('module github.com/Tencent/WeKnora\n'):
    raise SystemExit('Unexpected source module.')
(root/'.knoworder-upstream.json').write_text(json.dumps({'repository':sys.argv[3], 'tag':'v0.9.1', 'commit':sys.argv[2], 'format':'source-snapshot', 'built':False},indent=2)+'\n')
PY

[[ ! -e "$target" && ! -L "$target" ]] || { echo 'Target appeared during download; import cancelled.' >&2; exit 1; }
mv -- "$stage_dir" "$target"
python3 - "$repo_root" "$source_sha" <<'PY'
import json, sys
from pathlib import Path
path=Path(sys.argv[1])/'weknora-custom/upstream.lock.json'
data=json.loads(path.read_text())
if data['candidate_commit'] != sys.argv[2]:
    raise SystemExit('Lockfile mismatch: source is downloaded but lockfile was not changed.')
data.update(source_checkout_present=True, source_directory='weknora', source_format='source-snapshot', upstream_compiled=False)
path.write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n')
PY
printf 'WeKnora source imported: %s\nCommit: %s\nNot built or deployed.\n' "$target" "$actual_sha"
