// go-tailf 跟随文件末尾，持续把新增内容打印出来（类似 tail -f）。
// 适合看日志实时刷新。Ctrl+C 退出。
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

// tail 从文件当前末尾开始，把后续新增的每一行通过 lineFn 回调出去。
// 文件被截断（大小变小）时自动回到开头重读，避免丢数据。ctx 取消后返回。
func tail(ctx context.Context, path string, interval time.Duration, lineFn func(string)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	st, _ := f.Stat()
	if st != nil {
		f.Seek(st.Size(), io.SeekStart)
	}

	r := bufio.NewReader(f)
	for {
		line, err := r.ReadString('\n')
		if line != "" {
			lineFn(line)
		}
		if err != nil {
			if err == io.EOF {
				// 看文件是否被截断或轮转
				if cur, e := f.Stat(); e == nil {
					if cur.Size() < st.Size() {
						f.Seek(0, io.SeekStart)
						r.Reset(f) // 截断后 bufio 内部缓冲还指着旧位置，重置一下
						st = cur
					}
				}
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(interval):
				}
				continue
			}
			return err
		}
	}
}

func main() {
	interval := flag.Duration("i", 500*time.Millisecond, "轮询间隔")
	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "用法: go-tailf <文件>")
		os.Exit(1)
	}
	if err := tail(context.Background(), flag.Arg(0), *interval, func(line string) {
		fmt.Print(line)
	}); err != nil {
		fmt.Fprintln(os.Stderr, "打开失败:", err)
		os.Exit(1)
	}
}
