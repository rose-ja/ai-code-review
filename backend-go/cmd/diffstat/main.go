package main

import (
	"fmt"
	"os"

	"github.com/rose-ja/ai-code-review/backend-go/internal/diff"
)

func main() {
	// 接收命令行参数
	if len(os.Args) < 2 {
		fmt.Println("用法: diffstat <file.diff>")
		os.Exit(2)
	}

	f, err := os.Open(os.Args[1]) // 打开文件

	if err != nil {
		fmt.Println("打开文件失败:", err)
		os.Exit(1)
	}
	defer f.Close() // 函数结束前关闭文件

	stats, err := diff.Parse(f)
	if err != nil {
		fmt.Println("解析失败:", err)
		os.Exit(1)
	}

	fmt.Printf("changed files: %d\n", len(stats.Files))
	for _, item := range stats.Files {
		fmt.Printf("%-40s +%-4d -%-4d\n", item.Path, item.Added, item.Deleted)
	}
	fmt.Printf("total: +%d -%d\n", stats.TotalAdded, stats.TotalDeleted)
}
