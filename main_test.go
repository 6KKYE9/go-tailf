package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// startTail 在后台跑 tail，返回行 channel 和一个停止函数（停掉并等它退出，顺便关文件）。
func startTail(t *testing.T, path string) (<-chan string, func()) {
	t.Helper()
	lines := make(chan string, 16)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = tail(ctx, path, 5*time.Millisecond, func(line string) { lines <- line })
	}()
	return lines, func() {
		cancel()
		<-done
	}
}

// waitLine 等 channel 里出现想要的那一行，超时就失败。
func waitLine(t *testing.T, ch <-chan string, want string) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case got := <-ch:
			if got == want {
				return
			}
			t.Fatalf("收到意外的一行 %q，想要 %q", got, want)
		case <-deadline:
			t.Fatalf("等不到新增的行 %q", want)
		}
	}
}

func appendFile(t *testing.T, path, s string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(s); err != nil {
		t.Fatal(err)
	}
}

func TestTailFollowsAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, []byte("旧内容\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	lines, stop := startTail(t, path)
	defer stop()

	// 启动时从文件末尾开始，已有的旧内容不应该被打印出来
	select {
	case got := <-lines:
		t.Fatalf("不该输出历史内容，收到 %q", got)
	case <-time.After(50 * time.Millisecond):
	}

	appendFile(t, path, "新的一行\n")
	waitLine(t, lines, "新的一行\n")
}

func TestTailRereadsAfterTruncate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, []byte("history line is long\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	lines, stop := startTail(t, path)
	defer stop()
	time.Sleep(50 * time.Millisecond)

	// 模拟日志轮转：文件被清空重写，变短了
	if err := os.WriteFile(path, []byte("after rotate\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitLine(t, lines, "after rotate\n")
}

func TestTailMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.log")
	if err := tail(context.Background(), path, 5*time.Millisecond, func(string) {}); err == nil {
		t.Fatal("文件不存在应该返回错误")
	}
}
