.PHONY: build linux test examples

# 默认产物名 bobao
build:
	go build -o bobao .

linux:
	GOOS=linux GOARCH=amd64 go build -o bobao-linux .

# 大杂烩开奖频道的 systemd 执行文件名。源码留在仓库目录，不要只拷二进制。
kan28:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o kan28 .

test:
	go test ./...

examples:
	go run ./tools/gen_examples/
