#!/usr/bin/env bash
# Builds QUANTIXA.exe for 64-bit Windows 10 and 11, on Linux, macOS or Windows (Git Bash).
# Needs Go, Node, git and zip. The exe holds the committed source of the server: commit first.
set -euo pipefail
cd "$(dirname "$0")"
version=${VERSION:-1.0.0}
repo=../..
rm -rf dist && mkdir dist && touch dist/.gitkeep

( cd $repo/web && { [ -d node_modules ] || npm ci; } && NEXT_PUBLIC_MOCK=1 npm run build:static )
( cd $repo/web/out && zip -qr9X - . ) > dist/demo.zip
git -C $repo archive --format=tar HEAD | gzip -9n > dist/server.tar.gz
cp $repo/docker-compose.yml $repo/docker-compose.desktop.yml dist/
{
  cat $repo/NOTICE.md
  printf '\n\n======== GNU Affero General Public License ========\n\n'
  cat $repo/LICENSE
  printf '\n\n======== Go and golang.org/x/sys ========\n\n'
  cat "$(go list -m -f '{{.Dir}}' golang.org/x/sys)/LICENSE"
  printf '\n\n======== github.com/wailsapp/go-webview2 ========\n\n'
  cat "$(go list -m -f '{{.Dir}}' github.com/wailsapp/go-webview2)"/{,webviewloader/}LICENSE
} > dist/licenses.txt

go run github.com/tc-hib/go-winres@v0.3.3 make --in winres.json --arch amd64 --file-version "$version" --product-version "$version"
go vet . && go test .
GOOS=windows GOARCH=amd64 go vet .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o QUANTIXA.exe -ldflags "-s -w -H windowsgui ${LDFLAGS:-}
  -X main.version=$version -X main.revision=$(git rev-parse HEAD) -X main.sourceTime=$(git log -1 --format=%ct)" .
ls -l QUANTIXA.exe
