# go-build-from-src
Go build from source

https://go.dev/doc/install/source

```sh

wget https://go.dev/dl/go1.25.0.src.tar.gz
tar -xzf go1.25.0.src.tar.gz

which go
export GOROOT_BOOTSTRAP=/usr/local/go

# Run to get GOAMD64
cd example
go run .
cd ..
# set GOAMD64
# export GOAMD64=v1
# export GOAMD64=v2
# export GOAMD64=v3
# export GOAMD64=v4
echo $GOAMD64

cd go/src
./make.bash
# ./all.bash
cd ../..
file ./go/bin/go
./go/bin/go version

rm -rf ./go/doc ./go/misc ./go/test ./go/api
file ./go/bin/go
ls -lh  ./go/bin/go
strip ./go/bin/go
strip ./go/bin/gofmt
strip ./go/pkg/tool/linux_amd64/*

./go/bin/go version -m ./go/bin/go

tar -czf go1.25.0.linux-amd64.tar.gz --exclude='.git' --exclude='.github' --exclude='.gitattributes'  --exclude='.gitignore' go/

ls -lh

sudo rm -r /usr/local/go
sudo tar -C /usr/local -zxf go1.25.0.linux-amd64.tar.gz
go version
which go
file $(which go)
go version -m $(which go)

```