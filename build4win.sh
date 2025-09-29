rm -rf release
mkdir release
cp -r public release
GOOS=windows GOARCH=amd64 go build -o out.exe
mv out.exe release/screen_client.exe
