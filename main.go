package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// CopyOptions 复制选项
type CopyOptions struct {
	Source       string
	Destination  string
	Recursive    bool
	ShowProgress bool
	Workers      int    // 并发数
	VerifySHA256 bool   // 验证 SHA256
	GenerateSHA256 bool // 生成 SHA256 校验和
}

// CopyStats 复制统计
type CopyStats struct {
	TotalFiles  int64
	TotalBytes  int64
	CopiedFiles int64
	CopiedBytes int64
	Errors      []error
	mu          sync.Mutex
}

func main() {
	opts := parseArgs()

	// 执行复制
	stats := &CopyStats{}
	if err := runCopy(opts, stats); err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}

	// 打印统计
	fmt.Printf("\n✅ 复制完成！\n")
	fmt.Printf("   文件：%d 个\n", stats.CopiedFiles)
	fmt.Printf("   大小：%s\n", formatBytes(stats.CopiedBytes))
	if len(stats.Errors) > 0 {
		fmt.Printf("   错误：%d 个\n", len(stats.Errors))
	}
}

func parseArgs() *CopyOptions {
	args := os.Args[1:]
	if len(args) < 2 {
		printUsage()
		os.Exit(1)
	}

	opts := &CopyOptions{
		Workers: 4, // 默认 4 个并发
	}

	i := 0
	for i < len(args) {
		switch args[i] {
		case "-r", "--recursive":
			opts.Recursive = true
		case "-p", "--progress":
			opts.ShowProgress = true
		case "-w", "--workers":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &opts.Workers)
				i++
			}
		case "-v", "--verify":
			opts.VerifySHA256 = true
		case "--sha256":
			opts.GenerateSHA256 = true
		case "-h", "--help":
			printUsage()
			os.Exit(0)
		default:
			if !strings.HasPrefix(args[i], "-") {
				if opts.Source == "" {
					opts.Source = args[i]
				} else {
					opts.Destination = args[i]
				}
			}
		}
		i++
	}

	if opts.Source == "" || opts.Destination == "" {
		printUsage()
		os.Exit(1)
	}

	return opts
}

func printUsage() {
	fmt.Println(`文件复制工具 - copy_all

用法:
  copy_all [选项] <源路径> <目标路径>

选项:
  -r, --recursive    递归复制目录
  -p, --progress     显示复制进度
  -w, --workers <n>  并发数（默认 4）
  -v, --verify       验证目标文件 SHA256
  --sha256           生成校验和文件 (.sha256)
  -h, --help         显示帮助

示例:
  copy_all file.txt backup.txt           # 复制单个文件
  copy_all -r src/ backup/               # 递归复制目录
  copy_all -p -w 8 large.iso /backup/    # 8 并发 + 进度显示
  copy_all -v source.txt dest.txt        # 复制并验证 SHA256
  copy_all --sha256 file.txt backup.txt  # 复制并生成校验和文件`)
}

// runCopy 执行复制操作
func runCopy(opts *CopyOptions, stats *CopyStats) error {
	// 检查源路径
	info, err := os.Stat(opts.Source)
	if err != nil {
		return fmt.Errorf("源路径不存在：%w", err)
	}

	// 创建目标目录（如果需要）
	destDir := filepath.Dir(opts.Destination)
	if destDir != "" && destDir != "." {
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return fmt.Errorf("创建目标目录失败：%w", err)
		}
	}

	if info.IsDir() {
		if !opts.Recursive {
			return fmt.Errorf("源是目录，请使用 -r 选项")
		}
		return copyDir(opts, stats)
	}

	// 单文件复制
	srcHash, err := copyFile(opts.Source, opts.Destination, stats)
	if err != nil {
		return err
	}

	// SHA256 验证
	if opts.VerifySHA256 {
		dstHash, err := calculateSHA256(opts.Destination)
		if err != nil {
			return fmt.Errorf("计算目标文件 SHA256 失败：%w", err)
		}
		if srcHash != dstHash {
			return fmt.Errorf("SHA256 校验失败：源=%s, 目标=%s", srcHash, dstHash)
		}
		fmt.Printf("✓ SHA256 验证通过：%s\n", srcHash)
	}

	// 生成校验和文件
	if opts.GenerateSHA256 {
		sumPath := opts.Destination + ".sha256"
		hashLine := fmt.Sprintf("%s  %s\n", srcHash, filepath.Base(opts.Destination))
		if err := os.WriteFile(sumPath, []byte(hashLine), 0644); err != nil {
			return fmt.Errorf("写入校验和文件失败：%w", err)
		}
		fmt.Printf("✓ 校验和已保存至：%s\n", sumPath)
	}

	return nil
}

// copyDir 并发复制目录
func copyDir(opts *CopyOptions, stats *CopyStats) error {
	// 收集所有文件
	var files []string
	err := filepath.Walk(opts.Source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("遍历目录失败：%w", err)
	}

	// 计算总大小
	for _, f := range files {
		if info, err := os.Stat(f); err == nil {
			atomic.AddInt64(&stats.TotalFiles, 1)
			atomic.AddInt64(&stats.TotalBytes, info.Size())
		}
	}

	if opts.ShowProgress {
		fmt.Printf("开始复制 %d 个文件 (%s)...\n", stats.TotalFiles, formatBytes(stats.TotalBytes))
	}

	// 创建目标目录
	if err := os.MkdirAll(opts.Destination, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败：%w", err)
	}

	// 并发复制
	var wg sync.WaitGroup
	sem := make(chan struct{}, opts.Workers)

	for _, srcPath := range files {
		wg.Add(1)
		go func(src string) {
			defer wg.Done()
			sem <- struct{}{}        // 获取信号量
			defer func() { <-sem }() // 释放信号量

			// 计算相对路径
			relPath, err := filepath.Rel(opts.Source, src)
			if err != nil {
				stats.addError(fmt.Errorf("计算相对路径失败：%w", err))
				return
			}

			// 目标路径
			dstPath := filepath.Join(opts.Destination, relPath)

			// 创建目标目录
			dstDir := filepath.Dir(dstPath)
			if err := os.MkdirAll(dstDir, 0755); err != nil {
				stats.addError(fmt.Errorf("创建目录失败 %s: %w", dstDir, err))
				return
			}

			// 复制文件
			if _, err := copyFile(src, dstPath, stats); err != nil {
				stats.addError(err)
				return
			}

			// 显示进度
			if opts.ShowProgress {
				printProgress(stats)
			}
		}(srcPath)
	}

	wg.Wait()
	return nil
}

// copyFile 复制单个文件，返回源文件 SHA256
func copyFile(src, dst string, stats *CopyStats) (string, error) {
	// 打开源文件
	srcFile, err := os.Open(src)
	if err != nil {
		return "", fmt.Errorf("打开源文件失败 %s: %w", src, err)
	}
	defer srcFile.Close()

	// 计算源文件 SHA256
	srcHash, err := calculateSHA256(src)
	if err != nil {
		return "", fmt.Errorf("计算源文件 SHA256 失败：%w", err)
	}

	// 获取文件信息
	srcInfo, err := srcFile.Stat()
	if err != nil {
		return "", fmt.Errorf("获取文件信息失败：%w", err)
	}

	// 创建目标文件
	dstFile, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return "", fmt.Errorf("创建目标文件失败 %s: %w", dst, err)
	}
	defer dstFile.Close()

	// 复制内容（使用 32KB buffer）
	buf := make([]byte, 32*1024)
	written, err := io.CopyBuffer(dstFile, srcFile, buf)
	if err != nil {
		return "", fmt.Errorf("复制内容失败：%w", err)
	}

	// 更新统计
	atomic.AddInt64(&stats.CopiedFiles, 1)
	atomic.AddInt64(&stats.CopiedBytes, written)

	return srcHash, nil
}

// calculateSHA256 计算文件的 SHA256 值
func calculateSHA256(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败 %s: %w", filePath, err)
	}
	defer file.Close()

	hash := sha256.New()
	buf := make([]byte, 32*1024)
	for {
		n, err := file.Read(buf)
		if n > 0 {
			hash.Write(buf[:n])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("读取文件失败：%w", err)
		}
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// printProgress 打印进度
func printProgress(stats *CopyStats) {
	percent := float64(0)
	if stats.TotalFiles > 0 {
		percent = float64(stats.CopiedFiles) / float64(stats.TotalFiles) * 100
	}
	fmt.Printf("\r进度：%d/%d 文件 (%.1f%%) | %s/%s",
		stats.CopiedFiles, stats.TotalFiles, percent,
		formatBytes(stats.CopiedBytes), formatBytes(stats.TotalBytes))
}

// addError 添加错误
func (s *CopyStats) addError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Errors = append(s.Errors, err)
}

// formatBytes 格式化字节数
func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
