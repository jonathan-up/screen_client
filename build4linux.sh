rm -rf release
mkdir release
cp -r public release
GOOS=linux GOARCH=amd64 go build -o out.exe
mv out.exe release/screen_client
