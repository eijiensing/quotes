#!/usr/bin/env fish
if test -d dist
    rm -rf dist
end
mkdir dist

echo "Building frontend..."
cd frontend
pnpm install
pnpm build

mkdir -p ../dist/frontend
cp -r dist/* ../dist/frontend/
cd ..

echo "Building backend..."
cd backend
CGO_ENABLED=0 go build -o ../dist/backend
cd ..

cp Caddyfile dist/

set archive_name "quotes-deploy.tar.gz"
echo "Creating tarball $archive_name..."
tar -czf $archive_name -C dist .

rm -rf dist

echo "Build and packaging complete!"
echo "Output: $archive_name"
