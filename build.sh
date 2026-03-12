rm -rf ./dist
mkdir -p dist
cd backend && go mod tidy && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../dist/backend
cd ../ui && npm install && npm run build

