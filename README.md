# go-tailf

日志一直在滚，总不能让眼睛盯着、隔几秒手动刷新一下吧？

跟随文件末尾持续打印新增内容，类似 `tail -f`，适合看日志实时刷新。Ctrl+C 退出。

## 安装

```bash
go build -o go-tailf.exe
```

## 用法

```bash
go-tailf app.log
go-tailf -i 1s app.log      # 每秒轮询一次（默认 500ms）
```

## 测试

```bash
go test ./...
```

在临时文件上模拟了追加新行、日志轮转（截断重写）和文件不存在三种情况。

## 说明

零依赖纯 Go。文件被截断或轮转时会自动回到开头重读，避免丢数据。
