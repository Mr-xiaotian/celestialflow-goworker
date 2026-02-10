# 目标可执行文件路径
MAIN_BIN := bin/go_worker
MAIN_SRC := cmd/main.go

# 需要监视更新的源文件
SOURCES = $(wildcard go_worker/**/*.go) $(wildcard cmd/*.go)

# 默认目标
.PHONY: all
all: run

# 运行目标
.PHONY: run

# 构建目标
$(MAIN_BIN): $(SOURCES)
	go build -o $(MAIN_BIN) $(MAIN_SRC)
run: $(MAIN_BIN)
	@$(MAIN_BIN)

# 清理目标
.PHONY: clean
clean:
	rm -f $(MAIN_BIN)