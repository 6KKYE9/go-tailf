# go-tailf

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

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

## 说明

零依赖纯 Go。文件被截断或轮转时会自动回到开头重读，避免丢数据。
