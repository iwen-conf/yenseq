set -eu

rm -rf ./dist
mkdir -p dist
(cd backend && go mod tidy && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../dist/backend ./cmd/server)
(cd ui && npm install --audit=false --fund=false && npm run build)
mkdir -p dist/lazycat-injects
cp lazycat-injects/lzc-file-chooser-inject.js dist/lazycat-injects/lzc-file-chooser-inject.js
