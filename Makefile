# 目标可执行文件路径
MAIN_BIN := bin/main
MAIN_SRC := cmd/main.go

# 需要监视更新的源文件
SOURCES = $(wildcard internal/**/*.go) $(wildcard cmd/*.go)


.PHONY: all build run clean
all: build

# 编译目标
build: $(SOURCES)
	go build -o $(MAIN_BIN) $(MAIN_SRC)

# 构建目标
run: build
	@$(MAIN_BIN)

# 清理目标
clean:
	rm -f $(MAIN_BIN)